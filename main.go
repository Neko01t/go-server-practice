package main

import (
	"log"
	"net/http"
	"fmt"
)

func main() {
	fileserver := http.FileServer(http.Dir("./static"))
	http.Handle("/",fileserver)
	fmt.Printf("Server Startinf on port 8081")
	
	// first argument in ListenAndServe is port
	// second argument in ListenAndServe is mux
	if err:= http.ListenAndServe(":8081",nil);err!=nil {
		log.Fatal(err)
	}
}
