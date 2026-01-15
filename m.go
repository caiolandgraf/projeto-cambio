package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

type Rates struct {
	Base  string             `json:"base"`
	Date  string             `json:"date"`
	Rates map[string]float64 `json:"rates"`
}

func main() {
	argsWithoutProg := os.Args[1:]
	brValueArg := argsWithoutProg[0]
	destinyValue := argsWithoutProg[1]

	brValue, err := strconv.ParseFloat(brValueArg, 64)
	if err != nil {
		panic(err)
	}

	rawData, err := os.ReadFile("rates.json")

	if err != nil {
		fmt.Println("rates table dont found")
		return
	}

	data := Rates{}
	err = json.Unmarshal(rawData, &data)
	if err != nil {
		panic(err)
	}

	rate, ok := data.Rates[destinyValue]

	if !ok {
		fmt.Println("rate dont found")
		return
	}

	response := brValue * rate

	fmt.Println(response)
}
