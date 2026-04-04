package models

type Subject struct {
	Name    string `json:"name"`
	Credits int    `json:"credits"`
	Grade   int    `json:"grade"`
}

type Student struct {
	Name     string    `json:"name"`
	Course   int       `json:"course"`
	Subjects []Subject `json:"subjects"`
}
type StudentResponse struct {
	Name     string    `json:"name"`
	Course   int       `json:"course"`
	Subjects []Subject `json:"subjects"`
	Average  float64   `json:"average"`
}
