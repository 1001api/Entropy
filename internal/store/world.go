package store

import "time"

type World struct {
	Seed          int64
	Wall, Virtual time.Time
	Scale         float64
}

func (w World) At(now time.Time) time.Time {
	return w.Virtual.Add(time.Duration(float64(now.Sub(w.Wall)) * w.Scale))
}
