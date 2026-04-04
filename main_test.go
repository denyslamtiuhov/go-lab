package main

import "testing"

func TestAverage(t *testing.T) {
	math := Subject{"Math", 5}
	physics := Subject{"Physics", 5}

	student := Student{
		Name:   "Test",
		Course: 1,
		Grades: map[Subject]int{
			math:    100,
			physics: 100,
		},
	}

	avg := student.Average()

	if avg != 100 {
		t.Errorf("Expected 100, got %f", avg)
	}
}
func TestBestStudent(t *testing.T) {
	math := Subject{"Math", 5}

	s1 := Student{
		Name:   "A",
		Course: 1,
		Grades: map[Subject]int{
			math: 80,
		},
	}

	s2 := Student{
		Name:   "B",
		Course: 1,
		Grades: map[Subject]int{
			math: 100,
		},
	}

	students := []Student{s1, s2}

	best := BestStudent(students)

	if best.Name != "B" {
		t.Errorf("Expected B, got %s", best.Name)
	}
}
