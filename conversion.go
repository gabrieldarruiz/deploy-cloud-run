package main

import "math"

func toFahrenheit(celsius float64) float64 {
	return round(celsius*1.8 + 32)
}

func toKelvin(celsius float64) float64 {
	return round(celsius + 273.15)
}

func round(value float64) float64 {
	return math.Round(value*100) / 100
}
