package main

import (
	"fmt"
	"html/template"
	"net/http"
)

type Student struct {
	Username string
	Password string
}

var users = []Student{}

func showsignup(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/signup.html"))
	tmpl.Execute(w, nil)
}

func showlogin(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/login.html"))
	tmpl.Execute(w, nil)
}

func dashboard(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/dashboard.html"))
	tmpl.Execute(w, nil)
}

func signup(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/signup", http.StatusSeeOther)
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	users = append(users, Student{Username: username, Password: password})

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func login(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {

		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	for _, Student := range users {
		if Student.Username == username && Student.Password == password {
			http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)

	}

}

func main() {

	http.HandleFunc("/signup", showsignup)

	http.HandleFunc("/login", showlogin)

	http.HandleFunc("/signup-submit", signup)

	http.HandleFunc("/login-submit", login)

	http.HandleFunc("/dashboard", dashboard)

	fmt.Printf("let go Yanke the magnificent")

	http.ListenAndServe(":8080", nil)

}
