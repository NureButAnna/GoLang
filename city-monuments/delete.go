package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

func DeleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Видалення можливе лише через кнопку на сайті", http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "Некоректний id пам'ятки", http.StatusBadRequest)
		return
	}

	photos, err := getEditPhotos(id)
	if err != nil {
		serverError(w, err)
		return
	}
	err = deleteMonument(id)
	if err == sql.ErrNoRows {
		http.Error(w, "Пам'ятку не знайдено", http.StatusNotFound)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}

	for _, p := range photos {
		if strings.HasPrefix(p.Url, "images/") {
			if err := os.Remove(p.Url); err != nil {
				log.Println(err)
			}
		}
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func deleteMonument(id int) error {
	tx, err := database.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var locationId int
	err = tx.QueryRow("SELECT location_id FROM Monuments WHERE monument_id = ?", id).Scan(&locationId)
	if err != nil {
		return err
	}
	if _, err = tx.Exec("DELETE FROM Monuments WHERE monument_id = ?", id); err != nil {
		return err
	}
	_, err = tx.Exec(`
		DELETE FROM Locations
		WHERE location_id = ?
		  AND NOT EXISTS (SELECT 1 FROM Monuments WHERE location_id = ?)`,
		locationId, locationId)
	if err != nil {
		return err
	}
	return tx.Commit()
}
