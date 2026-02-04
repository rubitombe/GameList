package main

import "net/http"

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/login", connexion)
	http.HandleFunc("/signup", inscription)
	http.HandleFunc("/gamelist", gamelist)

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
}

func home(w http.ResponseWriter, r *http.Request) {

}

func connexion(w http.ResponseWriter, r *http.Request) {

}

func inscription(w http.ResponseWriter, r *http.Request) {

}

func gamelist(w http.ResponseWriter, r *http.Request) {

}
