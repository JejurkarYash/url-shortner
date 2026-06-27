package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// defint the request struct
type ShortenRequest struct {
	Url string `json:"url"`
	Tag string `json:"tag"`
}

func HandlePostRequest(w http.ResponseWriter, r *http.Request) {
	// Step 1 : Allocate the memory by initializing empty struct
	requestData := ShortenRequest{}
	//  Step 2 : Convert the request bytes into json and store it into struct
	err := json.NewDecoder(r.Body).Decode(&requestData)

	if err != nil {
		panic(err)
	}

	fmt.Println(requestData)
	// sending the url to the client
	w.Write([]byte(requestData.Url))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {

	w.WriteHeader(200)
	w.Write([]byte("OK"))
}

func main() {

	router := http.NewServeMux()

	// Routes
	router.HandleFunc("GET /", homeHandler)
	router.HandleFunc("POST /shorten", HandlePostRequest)

	server := http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	fmt.Println("Server is listening on port : 8080")
	if err := server.ListenAndServe(); err != nil {
		fmt.Println("Error : ")
		log.Fatal(server.ListenAndServe())
	}

}
