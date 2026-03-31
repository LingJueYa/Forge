package task

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// ————————————————————————————————————————
// 服务方余额
// ————————————————————————————————————————

// DeductVerifyFee 从服务方余额中扣除验证费。
// 验证失败时调用 —— 服务方为失败买单，用户零成本。
func (s *Store) DeductVerifyFee(ctx context.Context, providerID string, amount int64) error {
	_, err := s.db.Exec(ctx,
		`UPDATE provider_balances SET balance = balance - $1 WHERE provider_id = $2`,
		amount, providerID,
	)
	if err != nil {
		return fmt.Errorf("deduct verify fee: %w", err)
	}

	return nil
}

// GetBalance 查询服务方余额。
func (s *Store) GetBalance(ctx context.Context, providerID string) (int64, error) {
	var balance int64

	err := s.db.QueryRow(ctx,
		`SELECT balance FROM provider_balances WHERE provider_id = $1`, providerID,
	).Scan(&balance)

	if err != nil {
		if err == pgx.ErrNoRows {
			return 0, nil
		}
		return 0, fmt.Errorf("query balance: %w", err)
	}

	return balance, nil
}
