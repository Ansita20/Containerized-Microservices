package main

import (
	"encoding/json"
	"fmt"
	"time"
	details "github.com/Ansita20/Containerized-Microservices.git/details"
	"net/http"
	"log"
	"github.com/gorilla/mux"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Checking applicaion health")
	response := map[string]string{
		"status": "UP",
		"timestamp": time.Now().String(),
	}
	json.NewEncoder(w).Encode(response)
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("serving the homepage")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Application is up and running!")
}

func detailsHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Fetching the homepage")
	hostname, err := details.GetHostName()
	if err != nil {
		panic(err)
	}
	IP, _ := details.GetIP()
	fmt.Println(hostname, IP)
	response := map[string]string{
		"hostname": hostname,
		"ip": 		IP.String(),
	}
	json.NewEncoder(w).Encode(response)
}

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/health", healthHandler)
	r.HandleFunc("/", rootHandler)
	r.HandleFunc("/details", detailsHandler)
	log.Println("Server has started!")

	log.Println("Web server has started")
	log.Fatal(http.ListenAndServe(":8080", r))
}
