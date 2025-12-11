package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	fmt.Println("hello world")

	router := chi.NewRouter()

	// Serve static files for admin website (CSS, JS, images)
	// fileServer := http.FileServer(http.Dir("./static"))
	// router.Handle("/static/*", http.StripPrefix("/static/", fileServer))

	router.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	//home page
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		templ, err := template.ParseFiles("./templates/home.html")
		if err != nil {
			fmt.Println("index.html not found - ", err)
			return
		}
		templ.Execute(w, nil)
	})

	//index page
	router.Get("/admin/index", func(w http.ResponseWriter, r *http.Request) {
		templ, err := template.ParseFiles("./templates/index.html")
		if err != nil {
			fmt.Println("index.html not found - ", err)
			return
		}
		templ.Execute(w, nil)
	})

	log.Println("server running on http://127.0.0.1:8080")

	err := http.ListenAndServe("0.0.0.0:8080", router)
	if err != nil {
		log.Fatal("server failure")
	}

}
