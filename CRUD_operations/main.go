package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"strings"
	"net/http"
	// "net/url"
	"os"
)

type Todo struct {
	UserID    int    `json:"userId"`
	Id        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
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

func performGetReq() {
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

func performPostRequest() {
	todo := Todo{
		UserID:    23,
		Title:     "Master Golang",
		Completed: true,
	}

	jsonData, err := json.Marshal(todo)
	generateError(err, "Error while converting to json: ")
	jsonString := string(jsonData)

	jsonReader := strings.NewReader(jsonString)
	targetURL := "https://jsonplaceholder.typicode.com/todos"

	res, err := http.Post(targetURL, "Application: json", jsonReader)
	generateError(err, "Error while sending @POST request : ")

	defer res.Body.Close()

	data, err := ioutil.ReadAll(res.Body)
	generateError(err, "Error Reading response : ")

	var result map[string]int
	json.Unmarshal(data, &result)
	print(result["id"])
}

func main() {
	// performGetReq()
	performPostRequest()
}
