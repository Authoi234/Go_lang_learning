package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {
	res, err := http.Get("https://jsonplaceholder.typicode.com/todos")
	if err != nil {
		fmt.Println(">>%Error getting @GET response% : " , err)
		return
	}
	defer res.Body.Close()
	
	data, e := ioutil.ReadAll(res.Body)
	if e != nil {
		fmt.Println(">>%Error Reading response% : " , e)
		return
	}

	fmt.Println(string(data))
	
}