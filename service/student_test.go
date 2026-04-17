package service

import (
	"testing"

	"lab3/db"
	"lab3/models"

	"github.com/stretchr/testify/require"
)

// SUCCESS: додавання студента
func TestAddStudent_Success(t *testing.T) {

	s := NewStudentService()

	student := models.Student{
		Name:   "Denys",
		Course: 2,
	}

	result := s.AddStudent(student)

	require.Equal(t, "Denys", result.Name)
	require.Equal(t, 1, len(s.students))
}

// SUCCESS: середній бал
func TestCalculateAverage_Success(t *testing.T) {

	s := NewStudentService()

	student := models.Student{
		Name: "Denys",
		Subjects: []models.Subject{
			{Name: "Math", Credits: 3, Grade: 90},
			{Name: "Physics", Credits: 2, Grade: 80},
		},
	}

	avg := s.CalculateAverage(student)

	require.Equal(t, 86.0, avg)
}

// SUCCESS: найкращий студент
func TestGetBestStudent_Success(t *testing.T) {

	s := NewStudentService()

	s.students = []models.Student{
		{
			Name: "Denys",
			Subjects: []models.Subject{
				{Name: "Math", Credits: 3, Grade: 90},
			},
		},
		{
			Name: "Anna",
			Subjects: []models.Subject{
				{Name: "Math", Credits: 3, Grade: 70},
			},
		},
	}

	best := s.GetBestStudent()

	require.Equal(t, "Denys", best.Name)
}

// EDGE CASE: 0 кредитів
func TestCalculateAverage_ZeroCredits(t *testing.T) {

	s := NewStudentService()

	student := models.Student{
		Name:     "Test",
		Subjects: []models.Subject{},
	}

	avg := s.CalculateAverage(student)

	require.Equal(t, 0.0, avg)
}

// FAIL CASE: порожній список студентів
func TestGetBestStudent_Empty(t *testing.T) {

	s := NewStudentService()

	best := s.GetBestStudent()

	require.Equal(t, "", best.Name)
}

func BenchmarkGetStudents(b *testing.B) {
	db.InitDB() // один раз

	s := NewStudentService()

	b.ResetTimer() //

	for i := 0; i < b.N; i++ {
		s.GetStudents()
	}
}

func BenchmarkGetStudents_NoCache(b *testing.B) {
	db.InitDB()
	s := NewStudentService()

	for i := 0; i < b.N; i++ {
		s.loaded = false
		_ = s.GetStudents()
	}
}
