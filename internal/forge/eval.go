package forge

// ————————————————————————————————————————
// 验收判定
// ————————————————————————————————————————

// Evaluate 根据执行结果判定验收是否通过。
//
// 纯函数：不读数据库、不调外部服务、不产生副作用。
// 可以直接单测，不需要 mock 任何东西。
func Evaluate(spec EvalSpec, exitCode int) *Result {
	checks := make([]CheckResult, 0, len(spec.Criteria))
	allPassed := true

	for _, c := range spec.Criteria {
		var passed bool
		var actual int

		switch c.Check {
		case "exit_code":
			actual = exitCode
			passed = actual == c.Expected
		}

		checks = append(checks, CheckResult{
			Name:     c.Name,
			Passed:   passed,
			Expected: c.Expected,
			Actual:   actual,
		})

		if !passed {
			allPassed = false
		}
	}

	verdict := Fail
	if allPassed {
		verdict = Pass
	}

	return &Result{
		Verdict: verdict,
		Checks:  checks,
	}
}
