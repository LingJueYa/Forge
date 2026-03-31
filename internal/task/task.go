package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LingJueYa/forge/internal/forge"
)

// ————————————————————————————————————————
// Status
// ————————————————————————————————————————

// Status 是任务状态。三个状态，没有第四个。
//
//	authorized → settling → completed
type Status string

const (
	Authorized Status = "authorized" // 资金已冻结，等待服务方提交结果
	Settling   Status = "settling"   // 验收完成，支付操作进行中
	Completed  Status = "completed"  // 全部完成（含上链）
)

// ————————————————————————————————————————
// Task
// ————————————————————————————————————————

// Task 是一次任务的完整记录。
type Task struct {
	ID             string
	SpecID         string
	SpecHash       string
	PaymentIntent  string
	Amount         int64
	VerifyFee      int64
	Status         Status
	Verdict        forge.Verdict
	Result         *forge.Result
	EvidenceHash   string
	AnchorTx       string
	ProviderID     string
	IdempotencyKey string
	CreatedAt      time.Time
}

// ————————————————————————————————————————
// Store
// ————————————————————————————————————————

// Store 管理任务、规范和余额的数据库操作。
type Store struct {
	db *pgxpool.Pool
}

// NewStore 创建存储实例。
func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

// ————————————————————————————————————————
// 创建
// ————————————————————————————————————————

// Create 创建任务并记录预授权信息。
func (s *Store) Create(ctx context.Context, t *Task) error {
	_, err := s.db.Exec(ctx,
		`INSERT INTO tasks (id, spec_id, spec_hash, payment_intent, amount, verify_fee, status, provider_id, idempotency_key)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		t.ID, t.SpecID, t.SpecHash, t.PaymentIntent,
		t.Amount, t.VerifyFee, Authorized,
		t.ProviderID, t.IdempotencyKey,
	)
	if err != nil {
		return fmt.Errorf("insert task: %w", err)
	}

	return nil
}

// ————————————————————————————————————————
// 查询
// ————————————————————————————————————————

// Get 读取任务。
func (s *Store) Get(ctx context.Context, id string) (*Task, error) {
	t := &Task{}
	var resultJSON []byte

	err := s.db.QueryRow(ctx,
		`SELECT id, spec_id, spec_hash, payment_intent, amount, verify_fee,
		        status, verdict, result, evidence_hash, anchor_tx,
		        provider_id, idempotency_key, created_at
		 FROM tasks WHERE id = $1`, id,
	).Scan(
		&t.ID, &t.SpecID, &t.SpecHash, &t.PaymentIntent,
		&t.Amount, &t.VerifyFee, &t.Status, &t.Verdict,
		&resultJSON, &t.EvidenceHash, &t.AnchorTx,
		&t.ProviderID, &t.IdempotencyKey, &t.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("query task: %w", err)
	}

	if resultJSON != nil {
		t.Result = &forge.Result{}
		if err := json.Unmarshal(resultJSON, t.Result); err != nil {
			return nil, fmt.Errorf("unmarshal result: %w", err)
		}
	}

	return t, nil
}

// ————————————————————————————————————————
// 状态流转
// ————————————————————————————————————————

// MarkSettling 标记任务进入结算阶段。
// 只有 authorized 状态的任务才能转入 —— 这是状态机的唯一入口。
// 返回影响行数为 0 表示已被处理（幂等）。
func (s *Store) MarkSettling(ctx context.Context, id string, verdict forge.Verdict, result *forge.Result) error {
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("marshal result: %w", err)
	}

	evidenceHash, err := result.Hash()
	if err != nil {
		return fmt.Errorf("hash result: %w", err)
	}

	tag, err := s.db.Exec(ctx,
		`UPDATE tasks
		 SET status = $1, verdict = $2, result = $3, evidence_hash = $4
		 WHERE id = $5 AND status = $6`,
		Settling, verdict, resultJSON, fmt.Sprintf("%x", evidenceHash),
		id, Authorized,
	)
	if err != nil {
		return fmt.Errorf("mark settling: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("task %s is not in authorized status", id)
	}

	return nil
}

// MarkCompleted 标记任务全部完成。
func (s *Store) MarkCompleted(ctx context.Context, id, anchorTx string) error {
	_, err := s.db.Exec(ctx,
		`UPDATE tasks SET status = $1, anchor_tx = $2 WHERE id = $3`,
		Completed, anchorTx, id,
	)
	if err != nil {
		return fmt.Errorf("mark completed: %w", err)
	}

	return nil
}

// FindSettling 查找所有中断的结算任务，用于崩溃恢复。
func (s *Store) FindSettling(ctx context.Context) ([]*Task, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, spec_id, spec_hash, payment_intent, amount, verify_fee,
		        status, verdict, provider_id, idempotency_key
		 FROM tasks WHERE status = $1`, Settling,
	)
	if err != nil {
		return nil, fmt.Errorf("query settling tasks: %w", err)
	}
	defer rows.Close()

	var tasks []*Task

	for rows.Next() {
		t := &Task{}
		err := rows.Scan(
			&t.ID, &t.SpecID, &t.SpecHash, &t.PaymentIntent,
			&t.Amount, &t.VerifyFee, &t.Status, &t.Verdict,
			&t.ProviderID, &t.IdempotencyKey,
		)
		if err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, t)
	}

	return tasks, rows.Err()
}
