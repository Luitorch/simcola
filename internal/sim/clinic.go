// Package sim simula la atención de un consultorio como un sistema de colas
// de eventos discretos: llegan pacientes, esperan en una fila única y los
// atiende el primer médico que se libera.
package sim

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
)

// Config es un escenario: cómo es el consultorio y cómo llega la gente.
// Los tiempos de atención van en minutos; la jornada, en horas.
type Config struct {
	Name            string   `json:"name"`
	Doctors         int      `json:"doctors"`
	ArrivalsPerHour float64  `json:"arrivals_per_hour"`
	Service         DistSpec `json:"service"`
	OpenHours       float64  `json:"open_hours"`
	// WarmupHours descarta el arranque en vacío. Para una jornada real va en
	// 0 (el consultorio sí abre vacío); para comparar con la teoría de estado
	// estable conviene descartar las primeras horas.
	WarmupHours   float64 `json:"warmup_hours"`
	TargetWaitMin float64 `json:"target_wait_min"`
}

func (c Config) Validate() error {
	var errs []error
	if c.Doctors < 1 {
		errs = append(errs, fmt.Errorf("doctors debe ser al menos 1 (vino %d)", c.Doctors))
	}
	if c.ArrivalsPerHour <= 0 {
		errs = append(errs, fmt.Errorf("arrivals_per_hour debe ser positivo (vino %v)", c.ArrivalsPerHour))
	}
	if c.OpenHours <= 0 {
		errs = append(errs, fmt.Errorf("open_hours debe ser positivo (vino %v)", c.OpenHours))
	}
	if c.WarmupHours < 0 || c.WarmupHours >= c.OpenHours {
		errs = append(errs, fmt.Errorf("warmup_hours debe estar entre 0 y open_hours (vino %v)", c.WarmupHours))
	}
	if c.TargetWaitMin < 0 {
		errs = append(errs, fmt.Errorf("target_wait_min no puede ser negativo (vino %v)", c.TargetWaitMin))
	}
	if _, err := c.Service.Sampler(); err != nil {
		errs = append(errs, fmt.Errorf("service: %w", err))
	}
	return errors.Join(errs...)
}

// LoadConfig lee un escenario JSON. Rechaza campos desconocidos para que un
// error de tipeo no pase silencioso.
func LoadConfig(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	var c Config
	if err := dec.Decode(&c); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	if err := c.Validate(); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

// Result son las métricas de una corrida (un día simulado).
type Result struct {
	Patients    int     // llegaron dentro de la ventana medida
	Completed   int     // atendidos en total, incluido el calentamiento
	MeanWait    float64 // minutos
	P90Wait     float64
	MaxWait     float64
	OverTarget  float64 // fracción que esperó más que TargetWaitMin
	Utilization float64 // fracción del horario en que los médicos están ocupados
	MeanQueue   float64 // personas esperando, promedio en el tiempo
	MaxQueue    float64
	Overtime    float64 // minutos desde el cierre hasta que sale el último paciente
}

// Run simula una jornada. Las puertas cierran a OpenHours: no entra nadie
// más, pero quien ya está en la fila se atiende.
func Run(cfg Config, seed uint64) (Result, error) {
	if err := cfg.Validate(); err != nil {
		return Result{}, err
	}
	service, _ := cfg.Service.Sampler()
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))

	closeAt := cfg.OpenHours * 60
	warmup := cfg.WarmupHours * 60
	meanGap := 60 / cfg.ArrivalsPerHour

	var (
		s             scheduler
		arrivals      []float64 // minuto de llegada de cada paciente, por id
		queue         []int
		head          int
		free          = cfg.Doctors
		waits         []float64
		completed     int
		lastDeparture float64
	)
	queueLen := newTimeWeighted(warmup, closeAt)
	busy := newTimeWeighted(warmup, closeAt)
	waiting := func() float64 { return float64(len(queue) - head) }

	startService := func(p int, now float64) {
		free--
		busy.set(now, float64(cfg.Doctors-free))
		if a := arrivals[p]; a >= warmup {
			waits = append(waits, now-a)
		}
		s.schedule(now+service(rng), evServiceEnd, p)
	}

	if first := rng.ExpFloat64() * meanGap; first < closeAt {
		s.schedule(first, evArrival, 0)
	}
	for {
		ev, ok := s.next()
		if !ok {
			break
		}
		now := ev.at
		switch ev.kind {
		case evArrival:
			p := len(arrivals)
			arrivals = append(arrivals, now)
			if free > 0 {
				startService(p, now)
			} else {
				queue = append(queue, p)
				queueLen.set(now, waiting())
			}
			if next := now + rng.ExpFloat64()*meanGap; next < closeAt {
				s.schedule(next, evArrival, 0)
			}
		case evServiceEnd:
			completed++
			lastDeparture = now
			free++
			busy.set(now, float64(cfg.Doctors-free))
			if head < len(queue) {
				p := queue[head]
				head++
				queueLen.set(now, waiting())
				startService(p, now)
			}
			// En corridas largas la fila acumula ids ya atendidos al frente.
			if head > 1024 && head*2 > len(queue) {
				queue = append(queue[:0], queue[head:]...)
				head = 0
			}
		}
	}
	queueLen.finish()
	busy.finish()

	r := Result{
		Patients:    len(waits),
		Completed:   completed,
		MeanWait:    mean(waits),
		P90Wait:     percentile(waits, 0.9),
		Utilization: busy.mean() / float64(cfg.Doctors),
		MeanQueue:   queueLen.mean(),
		MaxQueue:    queueLen.max,
		Overtime:    max(0, lastDeparture-closeAt),
	}
	over := 0
	for _, w := range waits {
		r.MaxWait = max(r.MaxWait, w)
		if w > cfg.TargetWaitMin {
			over++
		}
	}
	if len(waits) > 0 {
		r.OverTarget = float64(over) / float64(len(waits))
	}
	return r, nil
}

// Report resume varias réplicas del mismo escenario.
type Report struct {
	Config      Config
	Reps        int
	Patients    Summary
	MeanWait    Summary
	P90Wait     Summary
	MaxWait     Summary
	OverTarget  Summary
	Utilization Summary
	MeanQueue   Summary
	MaxQueue    Summary
	Overtime    Summary
}

// Replicate corre reps jornadas independientes. La réplica i usa la semilla
// seed+i, así que el mismo comando siempre da los mismos números.
func Replicate(cfg Config, reps int, seed uint64) (Report, error) {
	if reps < 1 {
		return Report{}, fmt.Errorf("reps debe ser al menos 1 (vino %d)", reps)
	}
	cols := make([][]float64, 9)
	for i := range reps {
		r, err := Run(cfg, seed+uint64(i))
		if err != nil {
			return Report{}, err
		}
		vals := []float64{
			float64(r.Patients), r.MeanWait, r.P90Wait, r.MaxWait, r.OverTarget,
			r.Utilization, r.MeanQueue, r.MaxQueue, r.Overtime,
		}
		for j, v := range vals {
			cols[j] = append(cols[j], v)
		}
	}
	return Report{
		Config:      cfg,
		Reps:        reps,
		Patients:    Summarize(cols[0]),
		MeanWait:    Summarize(cols[1]),
		P90Wait:     Summarize(cols[2]),
		MaxWait:     Summarize(cols[3]),
		OverTarget:  Summarize(cols[4]),
		Utilization: Summarize(cols[5]),
		MeanQueue:   Summarize(cols[6]),
		MaxQueue:    Summarize(cols[7]),
		Overtime:    Summarize(cols[8]),
	}, nil
}
