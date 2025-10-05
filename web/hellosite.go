package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type Message struct {
	Text string `json:"msg"`
}

func sayHelloHandler(w http.ResponseWriter, r *http.Request) {

	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" {
		name = "morry"
	}

	txt := Message{Text: SayHello(name)}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(txt)
}

func SayHello(name string) string {
	return "hello " + name
}

func main() {
	http.HandleFunc("/", sayHelloHandler)
	fmt.Println("start serv in 8080")
	http.ListenAndServe(":8080", nil)
}
