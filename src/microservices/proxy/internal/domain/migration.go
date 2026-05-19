package domain

// MoviesMigrationPolicy реализует Strangler Fig / canary для /api/movies.
type MoviesMigrationPolicy struct {
	GradualMigration bool
	Percent          int
}

func (p MoviesMigrationPolicy) UseMoviesService(randN func(int) int) bool {
	if !p.GradualMigration {
		return true
	}

	switch {
	case p.Percent >= 100:
		return true
	case p.Percent <= 0:
		return false
	default:
		return randN(100) < p.Percent
	}
}
