package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	monuments, err := getMonuments()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "index.html", monuments)
}

func CreateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		styles, err := getStyles()
		if err != nil {
			serverError(w, err)
			return
		}
		render(w, "create.html", struct{ Styles []Style }{styles})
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
	photos, err := savePhotos(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	monumentId, err := saveMonument(r, architects, photos)
	if err != nil {
		removePhotos(photos)
		log.Println(err)
		http.Error(w, "Не вдалося додати пам'ятку: перевірте введені дані, зокрема роки", http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/monument?id=%d", monumentId), http.StatusSeeOther)
}

func getMonuments() ([]Monument, error) {
	rows, err := database.Query(`
		SELECT m.monument_id, m.name, m.type, m.built_from, m.built_to,
		       m.protection_status, s.style_name,
		       CONCAT_WS(', ', l.street, l.building_number),
		       (SELECT GROUP_CONCAT(CONCAT(a.first_name, ' ', a.last_name) SEPARATOR ', ')
		        FROM MonumentArchitects ma
		        JOIN Architects a ON ma.architect_id = a.architect_id
		        WHERE ma.monument_id = m.monument_id)
		FROM Monuments m
		LEFT JOIN ArchitecturalStyles s ON m.style_id = s.style_id
		JOIN Locations l ON m.location_id = l.location_id
		ORDER BY m.monument_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	monuments := []Monument{}
	for rows.Next() {
		m := Monument{}
		if err := rows.Scan(&m.Id, &m.Name, &m.Type, &m.BuiltFrom, &m.BuiltTo,
			&m.ProtectionStatus, &m.Style, &m.Address, &m.Architects); err != nil {
			return nil, err
		}
		monuments = append(monuments, m)
	}
	return monuments, rows.Err()
}

func getStyles() ([]Style, error) {
	rows, err := database.Query("SELECT style_id, style_name FROM ArchitecturalStyles ORDER BY style_name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	styles := []Style{}
	for rows.Next() {
		s := Style{}
		if err := rows.Scan(&s.Id, &s.Name); err != nil {
			return nil, err
		}
		styles = append(styles, s)
	}
	return styles, rows.Err()
}

func saveMonument(r *http.Request, architects []Architect, photos []NewPhoto) (int64, error) {
	tx, err := database.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`
		INSERT INTO Locations (street, building_number, district)
		VALUES (?, NULLIF(?, ''), NULLIF(?, ''))`,
		r.FormValue("street"), r.FormValue("building_number"), r.FormValue("district"))
	if err != nil {
		return 0, err
	}
	locationId, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	res, err = tx.Exec(`
		INSERT INTO Monuments (name, type, built_from, built_to,
		                       protection_status, description, style_id, location_id)
		VALUES (?, ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), ?)`,
		r.FormValue("name"), r.FormValue("type"),
		r.FormValue("built_from"), r.FormValue("built_to"),
		r.FormValue("protection_status"), r.FormValue("description"),
		r.FormValue("style_id"), locationId)
	if err != nil {
		return 0, err
	}
	monumentId, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	for _, a := range architects {
		architectId, err := findOrCreateArchitect(tx, a)
		if err != nil {
			return 0, err
		}
		_, err = tx.Exec("INSERT IGNORE INTO MonumentArchitects (monument_id, architect_id) VALUES (?, ?)",
			monumentId, architectId)
		if err != nil {
			return 0, err
		}
	}

	for _, p := range photos {
		_, err = tx.Exec("INSERT INTO Images (monument_id, img_url, photo_date) VALUES (?, ?, NULLIF(?, ''))",
			monumentId, p.Url, p.Date)
		if err != nil {
			return 0, err
		}
	}
	return monumentId, tx.Commit()
}

func parseArchitects(input string) ([]Architect, error) {
	architects := []Architect{}
	for _, fullName := range strings.Split(input, ",") {
		parts := strings.Fields(fullName)
		if len(parts) == 0 {
			continue
		}
		if len(parts) < 2 {
			return nil, errors.New("Вкажіть прізвище та ім'я архітектора")
		}
		architects = append(architects, Architect{
			LastName:   parts[0],
			FirstName:  parts[1],
			Patronymic: strings.Join(parts[2:], " "),
		})
	}
	return architects, nil
}

func findOrCreateArchitect(tx *sql.Tx, a Architect) (int64, error) {
	var id int64
	err := tx.QueryRow(`
		SELECT architect_id FROM Architects
		WHERE last_name = ? AND first_name = ?
		  AND (? = '' OR patronymic IS NULL OR patronymic = ?)
		LIMIT 1`,
		a.LastName, a.FirstName, a.Patronymic, a.Patronymic).Scan(&id)
	if err != sql.ErrNoRows {
		return id, err
	}

	res, err := tx.Exec(`
		INSERT INTO Architects (last_name, first_name, patronymic)
		VALUES (?, ?, NULLIF(?, ''))`,
		a.LastName, a.FirstName, a.Patronymic)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}
