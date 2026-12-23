package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

func EditHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "Некоректний id пам'ятки", http.StatusBadRequest)
		return
	}
	form, err := getEditForm(id)
	if err == sql.ErrNoRows {
		http.Error(w, "Пам'ятку не знайдено", http.StatusNotFound)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}

	if r.Method != http.MethodPost {
		render(w, "edit.html", form)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		log.Println(err)
		http.Error(w, "Не вдалося прочитати форму: усі фото разом мають бути до 50 МБ", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	architects, err := parseArchitects(r.FormValue("architects"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	newPhotos, err := savePhotos(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	deleted := selectedPhotos(form.Photos, r.Form["delete_photo"])

	if err := updateMonument(id, r, architects, newPhotos, deleted); err != nil {
		removePhotos(newPhotos)
		log.Println(err)
		http.Error(w, "Не вдалося зберегти зміни: перевірте введені дані, зокрема роки", http.StatusBadRequest)
		return
	}

	for _, p := range deleted {
		if strings.HasPrefix(p.Url, "images/") {
			if err := os.Remove(p.Url); err != nil {
				log.Println(err)
			}
		}
	}
	http.Redirect(w, r, fmt.Sprintf("/monument?id=%d", id), http.StatusSeeOther)
}

func getEditForm(id int) (EditForm, error) {
	f := EditForm{}
	err := database.QueryRow(`
		SELECT m.name, m.type, COALESCE(m.built_from, ''), COALESCE(m.built_to, ''),
		       COALESCE(m.protection_status, ''), COALESCE(m.description, ''), 
			   COALESCE(m.style_id, 0),
		       l.street, COALESCE(l.building_number, ''), COALESCE(l.district, ''),
		       COALESCE(l.latitude, ''), COALESCE(l.longitude, ''),
		       COALESCE((SELECT GROUP_CONCAT(CONCAT_WS(' ', a.last_name, a.first_name, a.patronymic)
		                                     ORDER BY a.last_name SEPARATOR ', ')
		                 FROM MonumentArchitects ma
		                 JOIN Architects a ON ma.architect_id = a.architect_id
		                 WHERE ma.monument_id = m.monument_id), '')
		FROM Monuments m
		JOIN Locations l ON m.location_id = l.location_id
		WHERE m.monument_id = ?`, id).Scan(
		&f.Name, &f.Type, &f.BuiltFrom, &f.BuiltTo,
		&f.ProtectionStatus, &f.Description, &f.StyleId,
		&f.Street, &f.BuildingNumber, &f.District,
		&f.Latitude, &f.Longitude, &f.Architects)
	if err != nil {
		return f, err
	}
	if f.Styles, err = getStyles(); err != nil {
		return f, err
	}
	f.Photos, err = getEditPhotos(id)
	return f, err
}

func getEditPhotos(monumentId int) ([]EditPhoto, error) {
	rows, err := database.Query("SELECT image_id, img_url FROM Images WHERE monument_id = ? ORDER BY image_id", monumentId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	photos := []EditPhoto{}
	for rows.Next() {
		p := EditPhoto{}
		if err := rows.Scan(&p.Id, &p.Url); err != nil {
			return nil, err
		}
		photos = append(photos, p)
	}
	return photos, rows.Err()
}

func selectedPhotos(photos []EditPhoto, ids []string) []EditPhoto {
	selected := []EditPhoto{}
	for _, p := range photos {
		for _, id := range ids {
			if id == strconv.Itoa(p.Id) {
				selected = append(selected, p)
				break
			}
		}
	}
	return selected
}

func updateMonument(id int, r *http.Request, architects []Architect, newPhotos []NewPhoto, deleted []EditPhoto) error {
	tx, err := database.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		UPDATE Monuments
		SET name = ?, type = ?, built_from = NULLIF(?, ''), built_to = NULLIF(?, ''),
		    protection_status = NULLIF(?, ''), description = NULLIF(?, ''), style_id = NULLIF(?, '')
		WHERE monument_id = ?`,
		r.FormValue("name"), r.FormValue("type"),
		r.FormValue("built_from"), r.FormValue("built_to"),
		r.FormValue("protection_status"), r.FormValue("description"),
		r.FormValue("style_id"), id)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`
		UPDATE Locations
		SET street = ?, building_number = NULLIF(?, ''), district = NULLIF(?, ''),
		    latitude = NULLIF(?, ''), longitude = NULLIF(?, '')
		WHERE location_id = (SELECT location_id FROM Monuments WHERE monument_id = ?)`,
		r.FormValue("street"), r.FormValue("building_number"), r.FormValue("district"),
		r.FormValue("latitude"), r.FormValue("longitude"), id)
	if err != nil {
		return err
	}

	keep := "0"
	args := []any{id}
	for _, a := range architects {
		architectId, err := findOrCreateArchitect(tx, a)
		if err != nil {
			return err
		}
		_, err = tx.Exec("INSERT IGNORE INTO MonumentArchitects (monument_id, architect_id) VALUES (?, ?)", id, architectId)
		if err != nil {
			return err
		}
		keep += ", ?"
		args = append(args, architectId)
	}
	_, err = tx.Exec("DELETE FROM MonumentArchitects WHERE monument_id = ? AND architect_id NOT IN ("+keep+")", args...)
	if err != nil {
		return err
	}

	for _, p := range deleted {
		if _, err := tx.Exec("DELETE FROM Images WHERE image_id = ?", p.Id); err != nil {
			return err
		}
	}
	for _, p := range newPhotos {
		_, err := tx.Exec("INSERT INTO Images (monument_id, img_url, photo_date) VALUES (?, ?, NULLIF(?, ''))",
			id, p.Url, p.Date)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
