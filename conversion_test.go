package main

import "testing"

func TestConversions(t *testing.T) {
	celsius := 28.5

	if got := toFahrenheit(celsius); got != 83.3 {
		t.Fatalf("expected fahrenheit 83.3, got %.2f", got)
	}

	if got := toKelvin(celsius); got != 301.65 {
		t.Fatalf("expected kelvin 301.65, got %.2f", got)
	}
}
