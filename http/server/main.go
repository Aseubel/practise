package main

import (
	"fmt"
	"io"
	"net/http"
)

func handler(res http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case "GET":
		res.Write([]byte("Hello, world!"))
	case "POST":
		body, _ := io.ReadAll(req.Body)
		fmt.Println(string(body))
		res.Write(body)
		res.Write([]byte("Got a POST request"))
	default:
		res.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/test", handler)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		return
	}
}
