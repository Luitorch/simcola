package queueing

import (
	"math"
	"testing"
)

func TestErlangCKnownValue(t *testing.T) {
	// c=2, a=1: a^c/c! · c/(c-a) = 1, suma k<c de a^k/k! = 2  =>  C = 1/3
	got, err := ErlangC(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-1.0/3) > 1e-12 {
		t.Fatalf("ErlangC(2,1) = %v, quería 1/3", got)
	}
}

func TestMMcReducesToMM1(t *testing.T) {
	// En M/M/1, Wq = ρ/(μ-λ).
	lambda, mu := 0.5, 1.0
	got, err := MeanWaitMMc(1, lambda, mu)
	if err != nil {
		t.Fatal(err)
	}
	want := (lambda / mu) / (mu - lambda)
	if math.Abs(got-want) > 1e-12 {
		t.Fatalf("Wq = %v, quería %v", got, want)
	}
}

func TestUnstableSystemIsAnError(t *testing.T) {
	if _, err := ErlangC(3, 3); err == nil {
		t.Fatal("carga igual a c debería dar error")
	}
	if _, err := ErlangC(3, 4.5); err == nil {
		t.Fatal("carga mayor a c debería dar error")
	}
}

func TestLargeSystemDoesNotOverflow(t *testing.T) {
	got, err := ErlangC(500, 480)
	if err != nil {
		t.Fatal(err)
	}
	if math.IsNaN(got) || got <= 0 || got >= 1 {
		t.Fatalf("ErlangC(500,480) = %v, quería una probabilidad en (0,1)", got)
	}
}
