package forge

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"
)

// ————————————————————————————————————————
// Verdict
// ————————————————————————————————————————

// Verdict 是验收的最终裁定：过，或者没过。
type Verdict string

const (
	Pass Verdict = "PASS"
	Fail Verdict = "FAIL"
)

// ————————————————————————————————————————
// CheckResult
// ————————————————————————————————————————

// CheckResult 是单条检查的执行结果。
type CheckResult struct {
	Name     string `json:"name"`
	Passed   bool   `json:"passed"`
	Expected int    `json:"expected"`
	Actual   int    `json:"actual"`
	Detail   string `json:"detail,omitempty"`
}

// ————————————————————————————————————————
// Result
// ————————————————————————————————————————

// Result 是一次完整验收的输出。
type Result struct {
	Verdict  Verdict       `json:"verdict"`
	Checks   []CheckResult `json:"checks"`
	Duration time.Duration `json:"duration_ns"`
}

// Hash 计算验收结果的内容摘要。
func (r Result) Hash() ([32]byte, error) {
	b, err := json.Marshal(r)
	if err != nil {
		return [32]byte{}, fmt.Errorf("marshal result: %w", err)
	}

	return sha256.Sum256(b), nil
}
