package main

import "database/sql"

type Monument struct {
	Id               int
	Name             string
	Type             string
	BuiltFrom        sql.NullInt64
	BuiltTo          sql.NullInt64
	ProtectionStatus sql.NullString
	Style            sql.NullString
	Address          string
	Architects       sql.NullString
}

type Architect struct {
	LastName   string
	FirstName  string
	Patronymic string
}

type Style struct {
	Id   int
	Name string
}

type Image struct {
	Id   int
	Url  string
	Date sql.NullTime
}

type NewPhoto struct {
	Url  string
	Date string
}

type MonumentDetails struct {
	Name             string
	Type             string
	BuiltFrom        sql.NullInt64
	BuiltTo          sql.NullInt64
	ProtectionStatus sql.NullString
	Description      sql.NullString
	Style            sql.NullString
	StyleDescription sql.NullString
	StylePeriod      sql.NullString
	Address          string
	District         sql.NullString
	Latitude         sql.NullString
	Longitude        sql.NullString
	Architects       []MonumentArchitect
	Restorations     []Restoration
	Images           []Image
}

type MonumentArchitect struct {
	FullName     string
	BirthYear    sql.NullInt64
	DeathYear    sql.NullInt64
	Contribution sql.NullString
}

type Restoration struct {
	Year         int
	Description  sql.NullString
	Organization sql.NullString
}

type EditForm struct {
	Name             string
	Type             string
	BuiltFrom        string
	BuiltTo          string
	ProtectionStatus string
	Description      string
	StyleId          int
	Street           string
	BuildingNumber   string
	District         string
	Latitude         string
	Longitude        string
	Architects       string
	Styles           []Style
	Photos           []EditPhoto
}

type EditPhoto struct {
	Id  int
	Url string
}

type StatRow struct {
	Label   string
	Count   int
	Percent int
}

type MonumentLink struct {
	Id   int
	Name string
}

type Analytics struct {
	MonumentsTotal   int
	ArchitectsTotal  int
	RestorationTotal int
	PopularStyles    string
	RareStyles       string
	Styles           []StatRow
	Architects       []StatRow
	Centuries        []StatRow
	Districts        []StatRow
	NotRestored      []MonumentLink
}
