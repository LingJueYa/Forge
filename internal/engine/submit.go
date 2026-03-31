package engine

import (
	"context"
	"fmt"

	"github.com/LingJueYa/forge/internal/forge"
	"github.com/LingJueYa/forge/internal/sandbox"
	"github.com/LingJueYa/forge/internal/settle"
	"github.com/LingJueYa/forge/internal/task"
)

// ————————————————————————————————————————
// 提交流程
// ————————————————————————————————————————

// Submit 是提交后的完整处理。
// 四步走：沙盒执行 → 验收判定 → 支付结算 → 链上锚定。
func (e *Engine) Submit(ctx context.Context, taskID, workspace string) error {
	t, err := e.store.Get(ctx, taskID)
	if err != nil {
		return fmt.Errorf("get task: %w", err)
	}

	spec, err := e.store.GetSpec(ctx, t.SpecID)
	if err != nil {
		return fmt.Errorf("get spec: %w", err)
	}

	// 1. 在沙盒中跑验证
	exitCode, _, err := sandbox.Run(ctx, sandbox.RunConfig{
		Image:     "golang:1.24",
		Workspace: workspace,
		Cmd:       "go test ./...",
		TimeoutS:  spec.TimeoutS,
	})
	if err != nil {
		return fmt.Errorf("sandbox run: %w", err)
	}

	// 2. 验收判定
	result := forge.Evaluate(*spec, exitCode)

	// 3. 标记进入结算
	if err := e.store.MarkSettling(ctx, t.ID, result.Verdict, result); err != nil {
		return fmt.Errorf("mark settling: %w", err)
	}

	// 4. 执行支付
	if err := executeSettlement(ctx, e.store, t, result.Verdict); err != nil {
		return fmt.Errorf("settle: %w", err)
	}

	// 5. 链上锚定
	specHash, _ := spec.Hash()
	evidenceHash, _ := result.Hash()

	record := forge.AnchorRecord{
		SpecHash:     specHash,
		EvidenceHash: evidenceHash,
		Verdict:      result.Verdict,
		SettleAmount: settleAmount(t, result.Verdict),
	}

	txHash, err := e.anchor.Submit(ctx, record.Hash())
	if err != nil {
		// 上链失败不阻塞结算 —— 钱已经动了，证据后续补
		e.Log.Error("anchor failed, will retry", "task_id", t.ID, "error", err)
		txHash = ""
	}

	// 6. 标记完成
	return e.store.MarkCompleted(ctx, t.ID, txHash)
}

// ————————————————————————————————————————
// 结算执行
// ————————————————————————————————————————

// executeSettlement 根据裁定操作资金。
func executeSettlement(ctx context.Context, store *task.Store, t *task.Task, verdict forge.Verdict) error {
	switch verdict {

	case forge.Pass:
		if err := settle.Capture(ctx, t.PaymentIntent, t.IdempotencyKey+".capture"); err != nil {
			return err
		}
		return settle.Transfer(ctx,
			t.Amount-t.VerifyFee, "usd",
			t.ProviderID,
			t.IdempotencyKey+".transfer",
		)

	case forge.Fail:
		if err := settle.Release(ctx, t.PaymentIntent); err != nil {
			return err
		}
		return store.DeductVerifyFee(ctx, t.ProviderID, t.VerifyFee)
	}

	return fmt.Errorf("unknown verdict: %s", verdict)
}

func settleAmount(t *task.Task, verdict forge.Verdict) int64 {
	if verdict == forge.Pass {
		return t.Amount - t.VerifyFee
	}
	return 0
}
