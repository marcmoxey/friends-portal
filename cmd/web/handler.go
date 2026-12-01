package main

import (
	"html/template"
	"log"
	"net/http"
)

func home(w http.ResponseWriter, r *http.Request) {
	// Use the template.ParseFiles() function to read the template file into a template set
	// If there's an error, log the detailed error message
	// use the http.Error() function to send an Internal Server response to the user
	// Then return from the handler so no subsequent code is executed
	files := []string{
		"./assets/html/base.tmpl.html",
		"./assets/html/pages/home.tmpl.html",
		"./assets/html/partials/card.tmpl.html",
		"./assets/html/partials/status.tmpl.html",
	}
	ts, err := template.ParseFiles(files...)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// The use the Execute() method on the template set to write the template content as the response body.
	// The last parameter to Execute() represents any dynamic data the we want to pass in
	err = ts.ExecuteTemplate(w, "base", nil)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}

}

func healthz(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}
