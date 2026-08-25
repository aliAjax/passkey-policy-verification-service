package audit

type HashChain struct{ Last string }

func (h *HashChain) Append(id string) { h.Last = id }
