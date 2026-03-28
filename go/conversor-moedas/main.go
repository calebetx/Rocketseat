package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type RateData struct {
	Base  string             `json:"base"`
	Date  string             `json:"date"`
	Rates map[string]float64 `json:"rates"`
}

func main() {

	valor_em_brl, moeda_destino, err := getArgs()

	if err != nil {
		fmt.Println(err)
		return
	}

	rates, err := getRates()

	if err != nil {
		fmt.Println(err)
		return
	}

	if _, ok := rates[moeda_destino]; !ok {
		fmt.Printf("Moeda destino '%s' não encontrada nas taxas de câmbio.\n", moeda_destino)
		return
	}

	result := valor_em_brl * rates[moeda_destino]

	fmt.Printf("%.2f\n", result)
}

func getArgs() (float64, string, error) {
	args := os.Args[1:]

	if len(args) != 2 {
		return 0, "", fmt.Errorf("Número de argumentos inválido. Uso: ./convert <valor_em_brl> <moeda_destino>")
	}

	valor_em_brl, err := strconv.ParseFloat(args[0], 64)

	if err != nil {
		return 0, "", fmt.Errorf("Valor em BRL inválido")
	}

	if valor_em_brl <= 0 {
		return 0, "", fmt.Errorf("Valor em BRL deve ser maior que zero.")
	}

	moeda_destino := strings.ToUpper(args[1])

	return valor_em_brl, moeda_destino, nil
}

func getRates() (map[string]float64, error) {
	data, err := os.ReadFile("rates.json")
	if err != nil {
		return nil, fmt.Errorf("Erro ao ler o arquivo de taxas: %v", err)
	}

	var rate RateData
	if err := json.Unmarshal(data, &rate); err != nil {
		return nil, fmt.Errorf("Erro ao deserializar o JSON: %v", err)
	}

	return rate.Rates, nil
}
