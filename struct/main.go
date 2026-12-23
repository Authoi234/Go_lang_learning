package main

import "fmt"

type Person struct {
	FirstName string
	LastName  string
	Age       int
}

type Contact struct {
	Email string
	Phone string
}

// Use capital starting in properties of structs if you want to export them

type Address struct {
	House int
	Area string
	Division string
	State string
	Country string
}

type Employee struct {
	PersonDetails Person
	PersonContact Contact
	PersonAddress Address
	Role string
}

func main() {
	var authoi Person
	fmt.Println("Authoi person: ", authoi) // {  0}
	authoi.FirstName = "Md. Jawad Jabbar Khan"
	authoi.LastName = "Authoi"
	authoi.Age = 15
	fmt.Println("Authoi person: ", authoi) // {Md. Jawad Jabbar Khan Authoi 15}

	user1 := Person{
		FirstName: "Abul",
		LastName:  "alam",
		Age:       20,
	}
	fmt.Println("User1: ", user1)

	var user2 = new(Person) // gives pointer
	user2.FirstName = "Babul"
	user2.LastName = "alam"
	user2.Age = 19
	fmt.Println("user2: ", user2)
	fmt.Println("Age of Authoi: ", authoi.Age)

	var employee1 Employee
	employee1.PersonDetails = Person{
		FirstName: "Habul",
		LastName: "Alam",
		Age: 26,
	}
	employee1.PersonContact.Email = "habul@kabul.com"
	employee1.PersonContact.Phone = "1234567890"
	employee1.PersonAddress = Address{
		House: 12,
		Area: "Lumiose",
		Division: "Mone nai",
		State: "Kalos",
		Country: "Bangladesh",
	}
	employee1.Role = "QA engineer"
	fmt.Println(employee1)
}
