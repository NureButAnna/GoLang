package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	db, err := connectDB()
	if err != nil {
		log.Fatal("Немає з'єднання з БД: ", err)
	}
	defer db.Close()
	database = db

	http.HandleFunc("/", IndexHandler)
	http.HandleFunc("/create", CreateHandler)
	http.HandleFunc("/monument", MonumentHandler)
	http.HandleFunc("/edit", EditHandler)
	http.HandleFunc("/delete", DeleteHandler)
	http.HandleFunc("/analytics", AnalyticsHandler)

	http.Handle("/images/", http.StripPrefix("/images/", http.FileServer(http.Dir("images"))))

	fmt.Println("Сервер запущено: http://localhost:8181")
	log.Fatal(http.ListenAndServe(":8181", nil))
}
