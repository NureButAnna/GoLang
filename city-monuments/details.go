package main

import (
	"database/sql"
	"net/http"
	"strconv"
)

func MonumentHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "Некоректний id пам'ятки", http.StatusBadRequest)
		return
	}
	details, err := getMonumentDetails(id)
	if err == sql.ErrNoRows {
		http.Error(w, "Пам'ятку не знайдено", http.StatusNotFound)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "details.html", details)
}

func getMonumentDetails(id int) (MonumentDetails, error) {
	d := MonumentDetails{}
	err := database.QueryRow(`
		SELECT m.name, m.type, m.built_from, m.built_to, m.protection_status, m.description,
		       s.style_name, s.description, s.historical_period,
		       CONCAT_WS(', ', l.street, l.building_number), l.district, l.latitude, l.longitude
		FROM Monuments m
		LEFT JOIN ArchitecturalStyles s ON m.style_id = s.style_id
		JOIN Locations l ON m.location_id = l.location_id
		WHERE m.monument_id = ?`, id).Scan(
		&d.Name, &d.Type, &d.BuiltFrom, &d.BuiltTo, &d.ProtectionStatus, &d.Description,
		&d.Style, &d.StyleDescription, &d.StylePeriod,
		&d.Address, &d.District, &d.Latitude, &d.Longitude)
	if err != nil {
		return d, err
	}

	if d.Architects, err = getMonumentArchitects(id); err != nil {
		return d, err
	}
	if d.Restorations, err = getRestorations(id); err != nil {
		return d, err
	}
	d.Images, err = getImages(id)
	return d, err
}

func getMonumentArchitects(monumentId int) ([]MonumentArchitect, error) {
	rows, err := database.Query(`
		SELECT CONCAT_WS(' ', a.last_name, a.first_name, a.patronymic),
		       a.birth_year, a.death_year, ma.contribution
		FROM MonumentArchitects ma
		JOIN Architects a ON ma.architect_id = a.architect_id
		WHERE ma.monument_id = ?
		ORDER BY a.last_name`, monumentId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	architects := []MonumentArchitect{}
	for rows.Next() {
		a := MonumentArchitect{}
		if err := rows.Scan(&a.FullName, &a.BirthYear, &a.DeathYear, &a.Contribution); err != nil {
			return nil, err
		}
		architects = append(architects, a)
	}
	return architects, rows.Err()
}

func getRestorations(monumentId int) ([]Restoration, error) {
	rows, err := database.Query(`
		SELECT restoration_year, description, organization
		FROM RestorationHistory
		WHERE monument_id = ?
		ORDER BY restoration_year`, monumentId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	restorations := []Restoration{}
	for rows.Next() {
		rs := Restoration{}
		if err := rows.Scan(&rs.Year, &rs.Description, &rs.Organization); err != nil {
			return nil, err
		}
		restorations = append(restorations, rs)
	}
	return restorations, rows.Err()
}
