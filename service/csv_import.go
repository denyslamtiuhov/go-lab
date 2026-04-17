package service

import (
	"encoding/csv"
	"log"
	"os"

	"lab3/db"
)

func ImportCSV(filePath string) {
	file, err := os.Open(filePath)
	if err != nil {
		log.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)

	records, err := reader.ReadAll()
	if err != nil {
		log.Println("Error reading CSV:", err)
		return
	}

	for i, row := range records {
		if i == 0 {
			continue
		}

		name := row[0]
		course := row[1]
		math := row[2]
		physics := row[3]

		_, err := db.DB.Exec(
			"INSERT INTO students(name, course, math, physics) VALUES($1, $2, $3, $4)",
			name, course, math, physics,
		)

		if err != nil {
			log.Println("Insert error:", err)
		}
	}

	log.Println("CSV import finished")
}
