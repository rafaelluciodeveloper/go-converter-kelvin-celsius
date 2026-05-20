package main

import "fmt"

func kelvinParaCelsius(kelvin float64) float64 {
	return kelvin - 273.15
}

func main() {
	pontoEbulicaoKelvin := 373.15
	pontoEbulicaoCelsius := kelvinParaCelsius(pontoEbulicaoKelvin)
	fmt.Printf("Ponto de ebulição da água: %.2f K = %.2f °C\n", pontoEbulicaoKelvin, pontoEbulicaoCelsius)
}
