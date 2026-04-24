package main

import "fmt"

type Subject struct {
	Name    string
	Credits int
}

type Student struct {
	Name   string
	Course int
	Grades map[Subject]int
}

func (s Student) Average() float64 {
	total := 0
	credits := 0

	for subject, grade := range s.Grades {
		total += grade * subject.Credits
		credits += subject.Credits
	}

	return float64(total) / float64(credits)
}

func BestStudent(students []Student) Student {
	best := students[0]

	for _, s := range students {
		if s.Average() > best.Average() {
			best = s
		}
	}

	return best
}

func main() {
	math := Subject{"Math", 5}
	physics := Subject{"Physics", 4}

	s1 := Student{
		Name:   "Anna",
		Course: 2,
		Grades: map[Subject]int{
			math:    90,
			physics: 85,
		},
	}

	s2 := Student{
		Name:   "Ivan",
		Course: 2,
		Grades: map[Subject]int{
			math:    95,
			physics: 80,
		},
	}

	students := []Student{s1, s2}

best := BestStudent(students)

fmt.Println("=== RESULT ===")
fmt.Printf("Average of Anna: %.2f\n", s1.Average())
fmt.Printf("Average of Ivan: %.2f\n", s2.Average())
fmt.Println("Best student:", best.Name)
}
