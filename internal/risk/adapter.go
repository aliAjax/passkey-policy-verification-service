package risk

import "context"

type Scorer interface {
	Score(context.Context, Signal) int
}
type StaticScorer struct{ Value int }

func (s StaticScorer) Score(_ context.Context, _ Signal) int { return s.Value }
