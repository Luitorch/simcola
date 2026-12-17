package sim

import (
	"fmt"
	"math"
	"math/rand/v2"
)

// DistSpec describe una distribución de tiempos en minutos, tal como viene
// en el archivo de escenario.
type DistSpec struct {
	Type string  `json:"type"`         // "exp", "lognormal" o "fixed"
	Mean float64 `json:"mean"`         // media en minutos
	CV   float64 `json:"cv,omitempty"` // coeficiente de variación, solo lognormal
}

// Sampler devuelve una función que genera muestras de la distribución.
func (d DistSpec) Sampler() (func(*rand.Rand) float64, error) {
	if d.Mean <= 0 {
		return nil, fmt.Errorf("la media debe ser positiva (vino %v)", d.Mean)
	}
	switch d.Type {
	case "exp":
		mean := d.Mean
		return func(r *rand.Rand) float64 { return r.ExpFloat64() * mean }, nil
	case "lognormal":
		if d.CV <= 0 {
			return nil, fmt.Errorf("lognormal necesita cv > 0 (vino %v)", d.CV)
		}
		// Se parametriza por media y CV porque es lo que uno conoce del
		// consultorio ("una consulta dura 15 min, a veces mucho más").
		sigma2 := math.Log(1 + d.CV*d.CV)
		mu := math.Log(d.Mean) - sigma2/2
		sigma := math.Sqrt(sigma2)
		return func(r *rand.Rand) float64 { return math.Exp(mu + sigma*r.NormFloat64()) }, nil
	case "fixed":
		mean := d.Mean
		return func(*rand.Rand) float64 { return mean }, nil
	default:
		return nil, fmt.Errorf("tipo de distribución desconocido %q (usa exp, lognormal o fixed)", d.Type)
	}
}

func (d DistSpec) String() string {
	if d.Type == "lognormal" {
		return fmt.Sprintf("lognormal media %.1f min, cv %.2f", d.Mean, d.CV)
	}
	return fmt.Sprintf("%s media %.1f min", d.Type, d.Mean)
}
