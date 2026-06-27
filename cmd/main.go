package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// define the request struct
type ShortenRequest struct {
	Url string `json:"url"`
}

// structure of database
type UrlStore struct {
	Id          string    `json:"id"`
	OriginalUrl string    `json:"originalUrl"`
	ShortUrl    string    `json:"shortUrl"`
	CreatedAt   time.Time `json:"createdAt"`
}

// Declaring the in-memory storage
var UrlDB = make(map[string]UrlStore)

func HandlePostRequest(w http.ResponseWriter, r *http.Request) {
	requestData := ShortenRequest{}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&requestData); err != nil {

		fmt.Println("Decode Error : ", err)
		WriteError(w, http.StatusBadRequest, "Invalid Request Payload")
		return
	}
	if requestData.Url == "" {
		fmt.Println("Error: URL is Required!")
		WriteError(w, http.StatusBadRequest, "URL is Required!")
		return
	}

	fmt.Println(requestData)
	GenerateSlug(requestData.Url, len(requestData.Url))
	// sending the url to the client
	w.Write([]byte(requestData.Url))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, 200, "Server Running...")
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
