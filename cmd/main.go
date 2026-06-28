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

	// Generate the slug
	encoded := GenerateSlug(requestData.Url, len(requestData.Url))

	// pushing the data into map/DB
	UrlDB[encoded] = UrlStore{
		Id:          encoded,
		OriginalUrl: requestData.Url,
		ShortUrl:    encoded,
		CreatedAt:   time.Now(),
	}

	WriteJSON(w, http.StatusOK, encoded)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, 200, "Server Running...")
}

func HandleRedirect(w http.ResponseWriter, r *http.Request) {

	slug := r.PathValue("slug")

	if slug == "" {
		WriteError(w, http.StatusBadRequest, "Invalid Short URL!")
		return
	}

	// Checking In-Memory database
	storeData, exists := UrlDB[slug]

	if !exists {
		WriteError(w, http.StatusNotFound, "Short URL Not Found")
		return
	}

	http.Redirect(w, r, storeData.OriginalUrl, http.StatusFound)
}

func main() {

	// Multiplexer
	//  it routes the incoming request to it's appropriate handlers
	router := http.NewServeMux()

	// Routes
	router.HandleFunc("GET /", homeHandler)
	router.HandleFunc("POST /shorten", HandlePostRequest)
	router.HandleFunc("GET /{slug}", HandleRedirect)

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
