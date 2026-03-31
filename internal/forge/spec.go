package forge

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
)

// ————————————————————————————————————————
// EvalSpec
// ————————————————————————————————————————

// EvalSpec 是验收合约的定义。
// 服务方注册时提交，任务开始后锁定，锁定后不可修改。
type EvalSpec struct {
	Version  string      `json:"version"`
	TaskType string      `json:"task_type"`
	Criteria []Criterion `json:"criteria"`
	TimeoutS int         `json:"timeout_s"`
}

// Criterion 是一条验收条件。
// v0 只支持 exit_code —— 测试跑过就是过，没过就是没过。
type Criterion struct {
	Name     string `json:"name"`
	Check    string `json:"check"`
	Expected int    `json:"expected"`
}

// ————————————————————————————————————————
// 校验
// ————————————————————————————————————————

// Validate 拒绝不完整的规范进入系统。
func (s EvalSpec) Validate() error {
	if s.Version == "" {
		return errors.New("version is required")
	}

	if s.TaskType == "" {
		return errors.New("task type is required")
	}

	if len(s.Criteria) == 0 {
		return errors.New("at least one criterion is required")
	}

	if s.TimeoutS <= 0 {
		return errors.New("timeout must be positive")
	}

	for i, c := range s.Criteria {
		if c.Name == "" {
			return fmt.Errorf("criterion %d: name is required", i)
		}
		if c.Check == "" {
			return fmt.Errorf("criterion %d: check is required", i)
		}
	}

	return nil
}

// ————————————————————————————————————————
// 哈希
// ————————————————————————————————————————

// Hash 计算规范的内容摘要。
// 锁定后这个值不再变化，用于证明"验收规则就是这个版本"。
func (s EvalSpec) Hash() ([32]byte, error) {
	b, err := json.Marshal(s)
	if err != nil {
		return [32]byte{}, fmt.Errorf("marshal spec: %w", err)
	}

	return sha256.Sum256(b), nil
}
