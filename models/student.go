package models

type Student struct {
	Name   string         `json:"name"`
	Course int            `json:"course"`
	Grades map[string]int `json:"grades"`
}
