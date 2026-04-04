package service

import (
	"lab3/db"
	"lab3/models"
)

type StudentService struct {
	students []models.Student
}

func NewStudentService() *StudentService {
	return &StudentService{}
}

// додати студента
func (s *StudentService) AddStudent(student models.Student) models.Student {
	s.students = append(s.students, student)

	// ❗ перевірка перед записом в БД
	if db.DB != nil {
		query := "INSERT INTO students(name, course) VALUES($1, $2)"
		db.DB.Exec(query, student.Name, student.Course)
	}

	return student
}

// отримати всіх (з slice)
func (s *StudentService) GetStudents() []models.Student {
	return s.students
}

// середній бал
func (s *StudentService) CalculateAverage(student models.Student) float64 {
	var totalCredits int
	var weightedSum int

	for _, sub := range student.Subjects {
		weightedSum += sub.Grade * sub.Credits
		totalCredits += sub.Credits
	}

	if totalCredits == 0 {
		return 0
	}

	return float64(weightedSum) / float64(totalCredits)
}

// найкращий студент
func (s *StudentService) GetBestStudent() models.Student {
	var best models.Student
	var bestAvg float64

	for i, st := range s.students {
		avg := s.CalculateAverage(st)

		if i == 0 || avg > bestAvg {
			best = st
			bestAvg = avg
		}
	}

	return best
}
