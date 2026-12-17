package sim

import (
	"math"
	"slices"
)

// timeWeighted acumula el promedio en el tiempo de una variable que cambia
// a saltos (largo de cola, médicos ocupados), contando solo lo que cae
// dentro de la ventana [from, to].
type timeWeighted struct {
	from, to float64
	last     float64
	value    float64
	area     float64
	max      float64
}

func newTimeWeighted(from, to float64) *timeWeighted {
	return &timeWeighted{from: from, to: to, last: 0}
}

func (tw *timeWeighted) set(now, v float64) {
	a := max(tw.last, tw.from)
	b := min(now, tw.to)
	if b > a {
		tw.area += tw.value * (b - a)
		// El valor que venía de antes de la ventana también cuenta para el
		// máximo si siguió vigente dentro de ella.
		tw.max = max(tw.max, tw.value)
	}
	tw.last = now
	tw.value = v
	if now >= tw.from && now <= tw.to {
		tw.max = max(tw.max, v)
	}
}

// finish cierra la cuenta hasta el final de la ventana, por si el último
// cambio fue antes de que terminara.
func (tw *timeWeighted) finish() {
	tw.set(max(tw.last, tw.to), tw.value)
}

func (tw *timeWeighted) mean() float64 {
	if tw.to <= tw.from {
		return 0
	}
	return tw.area / (tw.to - tw.from)
}

// percentile con interpolación lineal; p entre 0 y 1.
func percentile(xs []float64, p float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := slices.Clone(xs)
	slices.Sort(s)
	pos := p * float64(len(s)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return s[lo]
	}
	frac := pos - float64(lo)
	return s[lo]*(1-frac) + s[hi]*frac
}

func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	var sum float64
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs))
}

// Summary es la media de una métrica entre réplicas con su intervalo de
// confianza al 95%.
type Summary struct {
	Mean      float64
	HalfWidth float64
	N         int
}

// Summarize calcula media e IC 95% con la t de Student.
func Summarize(xs []float64) Summary {
	n := len(xs)
	if n == 0 {
		return Summary{}
	}
	m := mean(xs)
	if n == 1 {
		return Summary{Mean: m, N: 1}
	}
	var ss float64
	for _, x := range xs {
		ss += (x - m) * (x - m)
	}
	sd := math.Sqrt(ss / float64(n-1))
	return Summary{Mean: m, HalfWidth: tCrit95(n-1) * sd / math.Sqrt(float64(n)), N: n}
}

// tCrit95 devuelve el valor crítico de t a dos colas para 95%. Tabla hasta
// 30 grados de libertad; de ahí en adelante la normal ya aproxima bien.
func tCrit95(df int) float64 {
	table := [...]float64{
		12.706, 4.303, 3.182, 2.776, 2.571, 2.447, 2.365, 2.306, 2.262, 2.228,
		2.201, 2.179, 2.160, 2.145, 2.131, 2.120, 2.110, 2.101, 2.093, 2.086,
		2.080, 2.074, 2.069, 2.064, 2.060, 2.056, 2.052, 2.048, 2.045, 2.042,
	}
	if df >= 1 && df <= len(table) {
		return table[df-1]
	}
	return 1.96
}
