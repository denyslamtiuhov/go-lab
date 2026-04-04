package service

import "lab3/models"

type StudentService struct {
	students []models.Student
}

func NewStudentService() *StudentService {
	return &StudentService{}
}

func (s *StudentService) AddStudent(student models.Student) models.Student {
	s.students = append(s.students, student)
	return student
}

func (s *StudentService) GetStudents() []models.Student {
	return s.students
}
