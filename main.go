package main

import (
	"fmt"
	"net/http"

	"lab3/db"
	"lab3/handlers"
	"lab3/service"
)

func main() {
	db.InitDB()

	service.ImportCSV("students.csv")

	http.HandleFunc("/student", handlers.CreateStudent)
	http.HandleFunc("/students", handlers.GetStudents)
	http.HandleFunc("/best-student", handlers.GetBestStudent)

	fmt.Println("Server started at :8081")
	http.ListenAndServe(":8081", nil)
}
