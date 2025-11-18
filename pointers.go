package main

import (
	"fmt"

	"github.com/UdayYendva/assignment/student"
)

func main() {
	s := student.NewCreatedStudent(1)
	fmt.Println("Student with id is created ")
	student.IgniteFunction(s)

}
