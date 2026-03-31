package engine

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/LingJueYa/forge/internal/anchor"
	"github.com/LingJueYa/forge/internal/forge"
	"github.com/LingJueYa/forge/internal/settle"
	"github.com/LingJueYa/forge/internal/task"
)

// ————————————————————————————————————————
// 错误分类
// ————————————————————————————————————————

// 业务错误 —— handler 根据类型决定 HTTP 状态码。
var (
	ErrValidation = errors.New("validation")
	ErrNotFound   = errors.New("not found")
	ErrPayment    = errors.New("payment")
)

// ————————————————————————————————————————
// Engine
// ————————————————————————————————————————

// Engine 是 Forge 的业务核心。
// 所有状态变更都从这里发起，handler 只负责解析请求和写响应。
type Engine struct {
	store  *task.Store
	anchor *anchor.Anchor
	Log    *slog.Logger
}

// New 创建引擎实例。
func New(store *task.Store, anc *anchor.Anchor, log *slog.Logger) *Engine {
	return &Engine{
		store:  store,
		anchor: anc,
		Log:    log,
	}
}

// ————————————————————————————————————————
// 规范
// ————————————————————————————————————————

// RegisterSpec 校验并注册验收规范。
func (e *Engine) RegisterSpec(ctx context.Context, id string, spec forge.EvalSpec, providerID string) ([32]byte, error) {
	if err := spec.Validate(); err != nil {
		return [32]byte{}, fmt.Errorf("%w: %w", ErrValidation, err)
	}

	if err := e.store.CreateSpec(ctx, id, spec, providerID); err != nil {
		return [32]byte{}, fmt.Errorf("store spec: %w", err)
	}

	hash, err := spec.Hash()
	if err != nil {
		return [32]byte{}, fmt.Errorf("hash spec: %w", err)
	}

	return hash, nil
}

// GetSpec 读取验收规范。
func (e *Engine) GetSpec(ctx context.Context, id string) (*forge.EvalSpec, error) {
	return e.store.GetSpec(ctx, id)
}

// ————————————————————————————————————————
// 任务
// ————————————————————————————————————————

// CreateTask 创建任务：确认规范存在 → 冻结资金 → 写入数据库。
func (e *Engine) CreateTask(ctx context.Context, id, specID, paymentMethod string, amount int64) (*task.Task, error) {
	spec, err := e.store.GetSpec(ctx, specID)
	if err != nil {
		return nil, fmt.Errorf("%w: spec %s: %w", ErrNotFound, specID, err)
	}

	specHash, err := spec.Hash()
	if err != nil {
		return nil, fmt.Errorf("hash spec: %w", err)
	}

	idempotencyKey := "task-" + id

	piID, err := settle.Authorize(ctx, amount, "usd", paymentMethod, idempotencyKey)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrPayment, err)
	}

	t := &task.Task{
		ID:             id,
		SpecID:         specID,
		SpecHash:       fmt.Sprintf("%x", specHash),
		PaymentIntent:  piID,
		Amount:         amount,
		VerifyFee:      50, // v0 固定 50 美分
		ProviderID:     "default",
		IdempotencyKey: idempotencyKey,
	}

	if err := e.store.Create(ctx, t); err != nil {
		return nil, fmt.Errorf("store task: %w", err)
	}

	return t, nil
}

// GetTask 读取任务。
func (e *Engine) GetTask(ctx context.Context, id string) (*task.Task, error) {
	return e.store.Get(ctx, id)
}
