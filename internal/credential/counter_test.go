package credential

import "testing"

func TestEvaluateCounter(t *testing.T) {
	cases := []struct {
		name           string
		previous, next uint32
		backup         bool
		want           CounterDecision
	}{
		{"increment", 1, 2, false, CounterAccepted},
		{"zero", 0, 0, false, CounterZero},
		{"rollback", 5, 4, false, CounterRollback},
		{"backup reset", 5, 0, true, CounterZero},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := EvaluateCounter(tc.previous, tc.next, tc.backup); got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}
