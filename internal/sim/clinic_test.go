package sim

import (
	"math"
	"testing"

	"simcola/internal/queueing"
)

// Con llegadas Poisson y atención exponencial el consultorio es una M/M/c, y
// en una corrida muy larga la espera promedio tiene que acercarse a la de
// Erlang C. Si esto falla, el motor tiene un error.
func TestMatchesErlangCInSteadyState(t *testing.T) {
	if testing.Short() {
		t.Skip("corrida larga")
	}
	cases := []struct {
		doctors int
		perHour float64
		meanMin float64
	}{
		{1, 2, 15},  // ρ = 0.50
		{3, 10, 15}, // ρ = 0.83
		{5, 16, 15}, // ρ = 0.80
	}
	for _, tc := range cases {
		cfg := Config{
			Doctors:         tc.doctors,
			ArrivalsPerHour: tc.perHour,
			Service:         DistSpec{Type: "exp", Mean: tc.meanMin},
			OpenHours:       100000,
			WarmupHours:     100,
		}
		r, err := Run(cfg, 7)
		if err != nil {
			t.Fatal(err)
		}
		lambda := tc.perHour / 60
		mu := 1 / tc.meanMin
		want, err := queueing.MeanWaitMMc(tc.doctors, lambda, mu)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("c=%d λ=%v/h: simulada %.2f min, teórica %.2f min", tc.doctors, tc.perHour, r.MeanWait, want)
		if rel := math.Abs(r.MeanWait-want) / want; rel > 0.05 {
			t.Errorf("c=%d λ=%v/h: espera simulada %.2f min, teórica %.2f min (error %.1f%%)",
				tc.doctors, tc.perHour, r.MeanWait, want, 100*rel)
		}
		rho := lambda / (float64(tc.doctors) * mu)
		if math.Abs(r.Utilization-rho) > 0.01 {
			t.Errorf("c=%d: utilización %.3f, teórica %.3f", tc.doctors, r.Utilization, rho)
		}
	}
}

func TestSameSeedSameResult(t *testing.T) {
	cfg := baseConfig()
	a, _ := Run(cfg, 42)
	b, _ := Run(cfg, 42)
	if a != b {
		t.Fatalf("misma semilla, resultados distintos:\n%+v\n%+v", a, b)
	}
	c, _ := Run(cfg, 43)
	if a == c {
		t.Fatal("semillas distintas dieron exactamente el mismo resultado")
	}
}

func TestEveryoneInsideWhenClosingIsServed(t *testing.T) {
	cfg := baseConfig()
	cfg.Doctors = 1
	cfg.ArrivalsPerHour = 8 // muy cargado: se forma fila y queda gente al cierre
	r, err := Run(cfg, 1)
	if err != nil {
		t.Fatal(err)
	}
	if r.Completed != r.Patients {
		t.Fatalf("llegaron %d y se atendieron %d", r.Patients, r.Completed)
	}
	if r.Overtime <= 0 {
		t.Fatalf("con esta carga debería haber tiempo extra, vino %v", r.Overtime)
	}
}

func TestNoWaitingWhenDoctorsAreIdle(t *testing.T) {
	cfg := baseConfig()
	cfg.Doctors = 50
	cfg.ArrivalsPerHour = 1
	cfg.Service = DistSpec{Type: "fixed", Mean: 5}
	r, err := Run(cfg, 3)
	if err != nil {
		t.Fatal(err)
	}
	if r.MeanWait != 0 || r.MaxQueue != 0 {
		t.Fatalf("nadie debería esperar: espera %v, cola máxima %v", r.MeanWait, r.MaxQueue)
	}
}

func TestValidateRejectsBadConfig(t *testing.T) {
	bad := []Config{
		{Doctors: 0, ArrivalsPerHour: 1, OpenHours: 8, Service: DistSpec{Type: "exp", Mean: 10}},
		{Doctors: 1, ArrivalsPerHour: 0, OpenHours: 8, Service: DistSpec{Type: "exp", Mean: 10}},
		{Doctors: 1, ArrivalsPerHour: 1, OpenHours: 8, WarmupHours: 8, Service: DistSpec{Type: "exp", Mean: 10}},
		{Doctors: 1, ArrivalsPerHour: 1, OpenHours: 8, Service: DistSpec{Type: "lognormal", Mean: 10}},
		{Doctors: 1, ArrivalsPerHour: 1, OpenHours: 8, Service: DistSpec{Type: "gamma", Mean: 10}},
	}
	for i, cfg := range bad {
		if err := cfg.Validate(); err == nil {
			t.Errorf("caso %d: debería ser inválido: %+v", i, cfg)
		}
	}
}

func TestReplicateIsReproducible(t *testing.T) {
	a, err := Replicate(baseConfig(), 10, 5)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Replicate(baseConfig(), 10, 5)
	if a.MeanWait != b.MeanWait || a.Utilization != b.Utilization {
		t.Fatal("Replicate con la misma semilla dio resultados distintos")
	}
	if a.MeanWait.HalfWidth <= 0 {
		t.Fatal("con 10 réplicas el intervalo de confianza no puede ser cero")
	}
}

func baseConfig() Config {
	return Config{
		Doctors:         3,
		ArrivalsPerHour: 10,
		Service:         DistSpec{Type: "lognormal", Mean: 15, CV: 0.6},
		OpenHours:       8,
		TargetWaitMin:   20,
	}
}
