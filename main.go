package main

import (
	"fmt"
	"net/http"

	"lab3/db"
	"lab3/handlers"
)

func main() {
	db.InitDB()

	http.HandleFunc("/student", handlers.CreateStudent)
	http.HandleFunc("/students", handlers.GetStudents)
	http.HandleFunc("/best-student", handlers.GetBestStudent)

	fmt.Println("Server started at :8081")
	http.ListenAndServe(":8081", nil)
}
