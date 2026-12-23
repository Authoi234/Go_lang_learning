package main

import (
	"fmt"
	"log"
)

func main() {
	var name string
	var height, weight float32

	fmt.Println("Please enter your name: ")
	_, error := fmt.Scan(&name)
	if error != nil{
		log.Fatal("Invalid input for name")
	}	

	fmt.Println("Please enter your weight: ")
	_, err := fmt.Scan(&weight)
	if err != nil{
		log.Fatal("Invalid input for weight")
	}	

	fmt.Println("Please enter your height: ")
	_, e := fmt.Scan(&height)
	if e != nil{
		log.Fatal("Invalid input for height")
	}	

	bmi := weight / (height*height)
	fmt.Printf("Welcome %s, Lets calculate your BMI\n", name)
	fmt.Printf("Your BMI is %.3f\n", bmi)

	switch {
	case bmi < 18.5:
		fmt.Println("Underweight")
	case bmi >= 18.5 && bmi < 24.9:
		fmt.Println("Normal weight")
	case bmi >= 25 && bmi < 29.9:
		fmt.Println("Overweight")
	default:
		fmt.Println("Obese")
	}
}