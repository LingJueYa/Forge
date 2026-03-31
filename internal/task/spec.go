package task

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/LingJueYa/forge/internal/forge"
)

// ————————————————————————————————————————
// 规范存储
// ————————————————————————————————————————

// CreateSpec 注册验收规范。
// 规范一旦注册就不可修改，hash 是唯一性约束。
func (s *Store) CreateSpec(ctx context.Context, id string, spec forge.EvalSpec, providerID string) error {
	hash, err := spec.Hash()
	if err != nil {
		return fmt.Errorf("hash spec: %w", err)
	}

	body, err := json.Marshal(spec)
	if err != nil {
		return fmt.Errorf("marshal spec: %w", err)
	}

	_, err = s.db.Exec(ctx,
		`INSERT INTO specs (id, hash, body, provider_id) VALUES ($1, $2, $3, $4)`,
		id, fmt.Sprintf("%x", hash), body, providerID,
	)
	if err != nil {
		return fmt.Errorf("insert spec: %w", err)
	}

	return nil
}

// GetSpec 读取验收规范。
func (s *Store) GetSpec(ctx context.Context, id string) (*forge.EvalSpec, error) {
	var body []byte

	err := s.db.QueryRow(ctx,
		`SELECT body FROM specs WHERE id = $1`, id,
	).Scan(&body)
	if err != nil {
		return nil, fmt.Errorf("query spec: %w", err)
	}

	var spec forge.EvalSpec
	if err := json.Unmarshal(body, &spec); err != nil {
		return nil, fmt.Errorf("unmarshal spec: %w", err)
	}

	return &spec, nil
}
