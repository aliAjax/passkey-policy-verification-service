package credential

type CounterDecision string

const (
	CounterAccepted CounterDecision = "accepted"
	CounterZero     CounterDecision = "zero_counter"
	CounterRollback CounterDecision = "rollback"
)

func EvaluateCounter(previous, next uint32, backupEligible bool) CounterDecision {
	if previous == 0 && next == 0 {
		return CounterZero
	}
	if next > previous {
		return CounterAccepted
	}
	if backupEligible && next == 0 {
		return CounterZero
	}
	return CounterRollback
}

func ApplyCounter(c Credential, next uint32) Credential {
	decision := EvaluateCounter(c.SignCount, next, c.BackupEligible)
	c.CounterAnomaly = decision == CounterRollback
	if decision == CounterAccepted {
		c.SignCount = next
	}
	return c
}
