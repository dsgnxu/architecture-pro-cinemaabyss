package domain

type IDGenerator interface {
	UniqueSuffix() int64
}

type NanoIDGenerator struct {
	Clock Clock
}

func (g NanoIDGenerator) UniqueSuffix() int64 {
	return g.Clock.Now().UnixNano()
}
