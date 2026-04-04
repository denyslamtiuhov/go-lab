package main

import (
	"fmt"
	"lab3/db"
	"lab3/handlers"
	"log"
	"net/http"
)

func main() {
	db.InitDB()

	http.HandleFunc("/student", handlers.CreateStudent)
	http.HandleFunc("/students", handlers.GetStudents)

	fmt.Println("Server started at :8081")

	log.Fatal(http.ListenAndServe(":8081", nil))
}
