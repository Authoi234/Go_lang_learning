package main

import (
	"fmt"
	"net/url"
)

func main() {
	myurl := "https://example.com:8080/path/to/resource?key1=value1&key2=value2"
	fmt.Printf("Type of URL: %T \n", myurl)

	parsedURL, err := url.Parse(myurl)
	if err != nil {
		fmt.Println(">>%Error Parsing URL% : ", err)
		return
	}

	fmt.Printf("Type of parsed URL: %T \n", parsedURL)

	// in url, Scheme is protocol
	// Host is the hostname and port number
	// RawQuery is the query string
	// Path is the path

	fmt.Println("Scheme: ", parsedURL.Scheme)
	fmt.Println("Host: ", parsedURL.Host)
	fmt.Println("Path: ", parsedURL.Path)
	fmt.Println("RawQuery: ", parsedURL.RawQuery)

	// ParsedURL can be modified just like a struct
	parsedURL.Path = "/OjanaPath"

	newUrl := parsedURL.String()
	fmt.Println(newUrl)
}
