package engine

import (
	"context"
)

// ————————————————————————————————————————
// 崩溃恢复
// ————————————————————————————————————————

// RecoverSettling 启动时找到所有中断的结算，逐个重试。
func (e *Engine) RecoverSettling(ctx context.Context) {
	tasks, err := e.store.FindSettling(ctx)
	if err != nil {
		e.Log.Error("find settling tasks", "error", err)
		return
	}

	for _, t := range tasks {
		e.Log.Info("recovering settlement", "task_id", t.ID, "verdict", t.Verdict)

		if err := executeSettlement(ctx, e.store, t, t.Verdict); err != nil {
			e.Log.Error("recover settlement failed", "task_id", t.ID, "error", err)
			continue
		}

		if err := e.store.MarkCompleted(ctx, t.ID, ""); err != nil {
			e.Log.Error("mark completed failed", "task_id", t.ID, "error", err)
			continue
		}
		e.Log.Info("recovered settlement", "task_id", t.ID)
	}
}
