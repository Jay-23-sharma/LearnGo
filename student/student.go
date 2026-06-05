package student

import "fmt"

type Stud struct {
	Name  string
	Roll  int
	Marks int
}

func AddStudent(students []Stud, newStudent Stud) []Stud {
	// t which means total and new here means the new students added
	return append(students, newStudent)
}

func DisplayStudents(student []Stud) {
	fmt.Println(student)
}

func FindTopper(students []Stud) (int, string) {
	highest := 0
	var s string
	for i := 0; i < len(students); i++ {
		if students[i].Marks > highest {
			highest = students[i].Marks
			s = students[i].Name
		}
	}
	return highest, s
}

func AverageMarks(tmarks int, count int) int {
	if count == 0 {
		return 0
	}
	return tmarks / count
}
