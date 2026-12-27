package infrastructure

import "math/rand"

type MathRNG struct {
	r *rand.Rand
}

func NovoMathRNG(seed int64) *MathRNG {
	return &MathRNG{r: rand.New(rand.NewSource(seed))}
}

func (m *MathRNG) Intn(n int) int {
	return m.r.Intn(n)
}
