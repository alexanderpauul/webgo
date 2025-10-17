package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "home.html")
	})
	http.HandleFunc("/styles.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "styles.css")
	})
	http.HandleFunc("/discussions", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "discussions.html")
	})
	http.HandleFunc("/community", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "community.html")
	})
	http.HandleFunc("/faqs", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "faqs.html")
	})

	log.Println("Server starting on port 8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
