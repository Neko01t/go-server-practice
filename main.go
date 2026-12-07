package main

import (
	"log"
	"net/http"
	"fmt"
)

func handleHello(w http.ResponseWriter, r *http.Request ){
	if r.Method != "GET"	{
		http.Error(w, "404 not found ", http.StatusNotFound )
	}
	fmt.Fprintf(w, "HELLLOOOO WORLD")
}


func main() {
	fileserver := http.FileServer(http.Dir("./static"))
	http.Handle("/",fileserver)
	
	http.HandleFunc("/hello",handleHello)
	fmt.Printf("Server Startinf on port 8081")
	
	// first argument in ListenAndServe is port
	// second argument in ListenAndServe is mux
	if err:= http.ListenAndServe(":8081",nil);err!=nil {
		log.Fatal(err)
	}
}
