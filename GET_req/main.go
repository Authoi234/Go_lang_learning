package main

import (
	"encoding/json"
	"fmt"
	// "io/ioutil"
	"net/http"
	"os"
)

type Todo struct {
	UserID    int    `json:"userId"`
	Id        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"Completed"`
}

func print(items ...any) {
	for _, item := range items {
		fmt.Printf("%v", item)
	}
	fmt.Printf("\n")
}

func generateError(err any, text string) {
	if err != nil {
		print(text, err)
		os.Exit(1)
	}
}

func main() {
	res, err := http.Get("https://jsonplaceholder.typicode.com/todos/1")
	generateError(err, ">>%Error getting @GET response% : ")
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		generateError(res.Status, ">>%Error getting Response%: ")
	}

	// data, err := ioutil.ReadAll(res.Body)
	// generateError(err, ">>%Error Reading response% : ")

	// print(string(data))

	var todo Todo
	json.NewDecoder(res.Body).Decode(&todo)
	generateError(err, ">>%Error Decoding% :")

	print(todo)
}