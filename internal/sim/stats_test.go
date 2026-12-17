package sim

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestPercentile(t *testing.T) {
	xs := []float64{5, 1, 4, 2, 3}
	tests := []struct{ p, want float64 }{
		{0, 1}, {0.5, 3}, {1, 5}, {0.9, 4.6},
	}
	for _, tt := range tests {
		if got := percentile(xs, tt.p); math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("percentile(%v) = %v, quería %v", tt.p, got, tt.want)
		}
	}
	if xs[0] != 5 {
		t.Error("percentile no debe reordenar el slice original")
	}
}

func TestTimeWeightedOnlyCountsTheWindow(t *testing.T) {
	tw := newTimeWeighted(10, 20)
	tw.set(0, 4)  // vale 4 desde el minuto 0...
	tw.set(15, 2) // ...hasta el 15; dentro de la ventana eso son 5 minutos
	tw.set(30, 0) // vale 2 del 15 al 30; dentro de la ventana, 5 minutos
	tw.finish()
	// (4·5 + 2·5) / 10 = 3
	if got := tw.mean(); math.Abs(got-3) > 1e-12 {
		t.Fatalf("promedio = %v, quería 3", got)
	}
	if tw.max != 4 {
		t.Fatalf("máximo = %v, quería 4 (el valor que venía de antes de la ventana)", tw.max)
	}
}

func TestLognormalHasTheRequestedMeanAndCV(t *testing.T) {
	sample, err := DistSpec{Type: "lognormal", Mean: 15, CV: 0.6}.Sampler()
	if err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewPCG(1, 2))
	xs := make([]float64, 200000)
	for i := range xs {
		xs[i] = sample(r)
	}
	m := mean(xs)
	var ss float64
	for _, x := range xs {
		ss += (x - m) * (x - m)
	}
	cv := math.Sqrt(ss/float64(len(xs)-1)) / m
	if math.Abs(m-15) > 0.15 {
		t.Errorf("media %.3f, quería 15", m)
	}
	if math.Abs(cv-0.6) > 0.02 {
		t.Errorf("cv %.3f, quería 0.6", cv)
	}
}

func TestSummarizeConfidenceInterval(t *testing.T) {
	s := Summarize([]float64{1, 2, 3, 4, 5})
	// media 3, desviación 1.5811, t(4) = 2.776  =>  2.776·1.5811/√5 = 1.963
	if s.Mean != 3 || math.Abs(s.HalfWidth-1.963) > 1e-3 {
		t.Fatalf("Summarize = %+v", s)
	}
}
