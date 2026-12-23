package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"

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

	res, err := http.Post(targetURL, "content-type: application/json", jsonReader)
	generateError(err, "Error while sending @POST request : ")

	defer res.Body.Close()

	data, err := ioutil.ReadAll(res.Body)
	generateError(err, "Error Reading response : ")

	var result map[string]int
	json.Unmarshal(data, &result)
	print(result["id"])
}

func performPutRequest() {
	todo := Todo{
		UserID:    2345,
		Title:     "Complete ostad",
		Completed: true,
	}

	jsonData, err := json.Marshal(todo)
	generateError(err, "Error parsing to json")
	Reader := strings.NewReader(string(jsonData))

	req, err := http.NewRequest("PUT", "https://jsonplaceholder.typicode.com/todos/1", Reader)
	generateError(err, "Error creating request")
	req.Header.Set("content-type", "Application/json")

	client := http.Client{}
	res, err := client.Do(req)
	generateError(err, "Error sending request")

	defer res.Body.Close()
	print(res.Status)
	data, _ := ioutil.ReadAll(res.Body)
	var responsedResult map[string]any
	json.Unmarshal(data, &responsedResult)
	print(responsedResult)
}

func performDeleteRequest() {
	req, err := http.NewRequest("DELETE", "https://jsonplaceholder.typicode.com/todos/1", nil)
	generateError(err, "Error making @DELETE request : ")

	client := http.Client{}
	res, err := client.Do(req)
	generateError(err, "Error sending @DELETE req : ")
	defer res.Body.Close()
	print(res.Status)
}

func performPatchRequest() {
	payload := map[string]any{
		"completed": true,
	}

	jsonData, err := json.Marshal(payload)
	generateError(err, "Error parsing payload to json : ")

	req, err := http.NewRequest("PATCH", "https://jsonplaceholder.typicode.com/todos/1", bytes.NewBuffer(jsonData))
	generateError(err, "Error making @Patch request : ")

	client := http.Client{}
	res, err := client.Do(req)
	generateError(err, "Error sending @Patch req : ")
	defer res.Body.Close()
	print(res.Status)
}

func main() {
	// performGetReq()
	// performPostRequest()
	// performPutRequest()
	// performDeleteRequest()
	performPatchRequest()
}
