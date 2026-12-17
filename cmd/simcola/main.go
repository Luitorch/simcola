// simcola simula un escenario de consultorio y muestra cómo cambian las
// esperas según cuántos médicos atiendan.
//
//	go run ./cmd/simcola -escenario scenarios/consultorio_basico.json -medicos 2-5
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"simcola/internal/queueing"
	"simcola/internal/sim"
)

func main() {
	path := flag.String("escenario", "", "archivo JSON con el escenario (obligatorio)")
	reps := flag.Int("reps", 30, "cantidad de jornadas simuladas")
	seed := flag.Uint64("semilla", 42, "semilla aleatoria; la misma semilla repite los mismos números")
	doctors := flag.String("medicos", "", `cantidad de médicos, o un rango como "2-5" para compararlos (por defecto, la del escenario)`)
	flag.Parse()

	if *path == "" {
		fmt.Fprintln(os.Stderr, "falta -escenario")
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*path, *reps, *seed, *doctors); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(path string, reps int, seed uint64, doctorsFlag string) error {
	cfg, err := sim.LoadConfig(path)
	if err != nil {
		return err
	}
	lo, hi := cfg.Doctors, cfg.Doctors
	if doctorsFlag != "" {
		if lo, hi, err = parseRange(doctorsFlag); err != nil {
			return err
		}
	}

	fmt.Println(cfg.Name)
	fmt.Printf("Llegadas: %.1f pacientes/h · Atención: %s · Jornada: %g h · Objetivo: esperar menos de %g min\n",
		cfg.ArrivalsPerHour, cfg.Service, cfg.OpenHours, cfg.TargetWaitMin)
	fmt.Printf("%d jornadas simuladas, semilla %d. Cada valor es la media ± el intervalo de confianza al 95%%.\n\n", reps, seed)

	showTheory := cfg.Service.Type == "exp"
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	header := "Médicos\tEspera prom. (min)\tEspera p90 (min)\tEsperan de más\tUtilización\tCola máx.\tTiempo extra (min)"
	if showTheory {
		header += "\tErlang C (min)"
	}
	fmt.Fprintln(w, header)

	for d := lo; d <= hi; d++ {
		c := cfg
		c.Doctors = d
		rep, err := sim.Replicate(c, reps, seed)
		if err != nil {
			return err
		}
		row := fmt.Sprintf("%d\t%s\t%s\t%s\t%s\t%s\t%s", d,
			num(rep.MeanWait), num(rep.P90Wait), pct(rep.OverTarget),
			pct(rep.Utilization), num(rep.MaxQueue), num(rep.Overtime))
		if showTheory {
			row += "\t" + theory(c)
		}
		fmt.Fprintln(w, row)
	}
	if err := w.Flush(); err != nil {
		return err
	}

	if showTheory {
		fmt.Println("\nErlang C es la espera de una M/M/c en estado estable (fila infinitamente larga).")
		fmt.Println("En una jornada que abre vacía la espera real suele ser menor, sobre todo con mucha carga.")
	}
	return nil
}

func theory(c sim.Config) string {
	wq, err := queueing.MeanWaitMMc(c.Doctors, c.ArrivalsPerHour/60, 1/c.Service.Mean)
	if err != nil {
		return "inestable"
	}
	return fmt.Sprintf("%.1f", wq)
}

func num(s sim.Summary) string { return fmt.Sprintf("%.1f ± %.1f", s.Mean, s.HalfWidth) }
func pct(s sim.Summary) string {
	return fmt.Sprintf("%.0f%% ± %.0f", 100*s.Mean, 100*s.HalfWidth)
}

func parseRange(s string) (int, int, error) {
	a, b, isRange := strings.Cut(s, "-")
	lo, err := strconv.Atoi(strings.TrimSpace(a))
	if err != nil {
		return 0, 0, fmt.Errorf("-medicos: %q no es un número", a)
	}
	hi := lo
	if isRange {
		if hi, err = strconv.Atoi(strings.TrimSpace(b)); err != nil {
			return 0, 0, fmt.Errorf("-medicos: %q no es un número", b)
		}
	}
	if lo < 1 || hi < lo {
		return 0, 0, fmt.Errorf("-medicos: rango inválido %q", s)
	}
	return lo, hi, nil
}
