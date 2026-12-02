package main

import (
	"fmt",
	"log",
	"net/http",
	"os"
)

func main(){

	port:= os.Getenv("PORT")
	if port == ""{
		port = "8000"
	}

	instance := os.Getenv("INSTANCE")
	if instance == ""{
		instance, _ = os.Hostname()
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){
		fmt.Fprintf(w, "<h1>Server %s</h1>", instance)
	})

	log.Printf("Listen at: %s", port)
	log.Fatal(http.ListenAndServer(":"+port, nil))
}