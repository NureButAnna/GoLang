package main

import (
	"net/http"
	"strings"
)

func AnalyticsHandler(w http.ResponseWriter, r *http.Request) {
	data, err := getAnalytics()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "analytics.html", data)
}

func getAnalytics() (Analytics, error) {
	a := Analytics{}
	err := database.QueryRow(`
		SELECT (SELECT COUNT(*) FROM Monuments),
		       (SELECT COUNT(*) FROM Architects),
		       (SELECT COUNT(*) FROM RestorationHistory)`).Scan(
		&a.MonumentsTotal, &a.ArchitectsTotal, &a.RestorationTotal)
	if err != nil {
		return a, err
	}

	a.Styles, err = getStats(`
		SELECT s.style_name, COUNT(*) AS total
		FROM Monuments m
		JOIN ArchitecturalStyles s ON m.style_id = s.style_id
		GROUP BY s.style_id, s.style_name
		ORDER BY total DESC, s.style_name`)
	if err != nil {
		return a, err
	}
	if n := len(a.Styles); n > 0 {
		a.PopularStyles = labelsWithCount(a.Styles, a.Styles[0].Count)
		a.RareStyles = labelsWithCount(a.Styles, a.Styles[n-1].Count)
	}

	a.Centuries, err = getStats(`
		SELECT CONCAT(ELT(century - 9, 'X', 'XI', 'XII', 'XIII', 'XIV', 'XV',
		                  'XVI', 'XVII', 'XVIII', 'XIX', 'XX', 'XXI'), ' століття'),
		       COUNT(*)
		FROM (SELECT (COALESCE(built_to, built_from) + 99) DIV 100 AS century
		      FROM Monuments) AS c
		WHERE century BETWEEN 10 AND 21
		GROUP BY century
		ORDER BY COUNT(*) DESC, century`)
	if err != nil {
		return a, err
	}

	a.Districts, err = getStats(`
		SELECT COALESCE(l.district, 'не вказано') AS district_name, COUNT(*) AS total
		FROM Monuments m
		JOIN Locations l ON m.location_id = l.location_id
		GROUP BY district_name
		ORDER BY total DESC, district_name`)
	if err != nil {
		return a, err
	}

	return a, err
}

func getStats(query string) ([]StatRow, error) {
	rows, err := database.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := []StatRow{}
	largest := 0
	for rows.Next() {
		s := StatRow{}
		if err := rows.Scan(&s.Label, &s.Count); err != nil {
			return nil, err
		}
		if s.Count > largest {
			largest = s.Count
		}
		stats = append(stats, s)
	}
	for i := range stats {
		stats[i].Percent = stats[i].Count * 100 / largest
	}
	return stats, rows.Err()
}

func labelsWithCount(stats []StatRow, count int) string {
	labels := []string{}
	for _, s := range stats {
		if s.Count == count {
			labels = append(labels, s.Label)
		}
	}
	return strings.Join(labels, ", ")
}
