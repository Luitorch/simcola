// Package queueing tiene fórmulas analíticas de teoría de colas. Sirven para
// validar el simulador en los casos donde existe solución exacta.
package queueing

import "fmt"

// ErlangC es la probabilidad de que un paciente tenga que esperar en una cola
// M/M/c con c servidores y carga ofrecida a = λ/μ (en erlangs). Requiere a < c.
//
// Se calcula con la recursión de Erlang B en lugar de la fórmula con
// factoriales, que se desborda con c grande.
func ErlangC(c int, a float64) (float64, error) {
	if c < 1 {
		return 0, fmt.Errorf("c debe ser al menos 1 (vino %d)", c)
	}
	if a <= 0 {
		return 0, fmt.Errorf("la carga debe ser positiva (vino %v)", a)
	}
	if a >= float64(c) {
		return 0, fmt.Errorf("sistema inestable: carga %.2f con %d servidores (la cola crece sin límite)", a, c)
	}
	b := 1.0
	for k := 1; k <= c; k++ {
		b = a * b / (float64(k) + a*b)
	}
	return float64(c) * b / (float64(c) - a*(1-b)), nil
}

// MeanWaitMMc es la espera promedio en fila (Wq) de una M/M/c en estado
// estable. lambda y mu en las mismas unidades de tiempo; el resultado sale
// en esa unidad.
func MeanWaitMMc(c int, lambda, mu float64) (float64, error) {
	pw, err := ErlangC(c, lambda/mu)
	if err != nil {
		return 0, err
	}
	return pw / (float64(c)*mu - lambda), nil
}
