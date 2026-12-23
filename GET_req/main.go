package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
)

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
	res, err := http.Get("https://jsonplaceholder.typicode.com/todos/1")
	makeError(err, ">>%Error getting @GET response% : ")
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		makeError(res.Status, ">>%Error getting Response%: ")
	}

	data, err := ioutil.ReadAll(res.Body)
	makeError(err, ">>%Error Reading response% : ")

	print(string(data))
}