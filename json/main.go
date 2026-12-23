package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Car struct {
	Model        string `json:"name"`
	Manufacturer string `json:"manufacturer"`
	Year         int    `json:"year"`
	IsNew        bool   `json:"isNew"`
}

func print(items ...any) {
	for _, item := range items {
		fmt.Printf("%v", item)
	}
	fmt.Printf("\n")
}

func makeError(err any, text string) {
	if err != nil {
		print(text, err,)
		os.Exit(1)
	}
}

func main() {
	car := Car{Model: "Lamborghini Temerario", Manufacturer: "Automibili Lamborghini", Year: 2023, IsNew: true}
	print("car is : ", car)
	// encoding
	jsonData, err := json.Marshal(car)
	makeError(err, "Error while encoding json")
	print(string(jsonData))
	// decoding
	var carData Car
	err = json.Unmarshal(jsonData, &carData)
	makeError(err, "Error while decoding json")
	print(carData)
}
