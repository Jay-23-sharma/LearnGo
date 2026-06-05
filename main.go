package main

import (
	"fmt"
	"learnstructs/student"
)

// type stu struct {
// 	Name  string
// 	Roll  int
// 	Marks int
// }

// func totalStu(s1 int, s2 int) {
// 	fmt.Println()
// }

// func printNames(s Stu) {
// 	fmt.Println(s)
// }

func main() {
	stu1 := []student.Stud{
		{Name: "Jay", Roll: 22, Marks: 99},
		{Name: "Vaibhav", Roll: 23, Marks: 98},
		{Name: "Ritik", Roll: 24, Marks: 97},
	}

	var totalMarks int
	for i := 0; i < len(stu1); i++ {
		totalMarks += stu1[i].Marks
	}

	fmt.Println(totalMarks)
	amarks := student.AverageMarks(totalMarks, len(stu1))
	fmt.Println(amarks)

	stu1 = student.AddStudent(stu1, student.Stud{Name: "Bunty", Roll: 23, Marks: 44})
	fmt.Println(stu1)

	highestMarks, hName := student.FindTopper(stu1)
	fmt.Printf("Highest marks in the batch is %d,\nand the name is %s\n", highestMarks, hName)

	student.DisplayStudents(stu1)

}
