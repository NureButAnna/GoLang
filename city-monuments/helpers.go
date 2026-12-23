package main

import (
	"html/template"
	"log"
	"net/http"
)

func render(w http.ResponseWriter, name string, data any) {
	tmpl, err := template.ParseFiles("templates/" + name)
	if err != nil {
		serverError(w, err)
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		log.Println(err)
	}
}

func serverError(w http.ResponseWriter, err error) {
	log.Println(err)
	http.Error(w, "Внутрішня помилка сервера", http.StatusInternalServerError)
}
