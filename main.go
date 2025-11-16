package main

import (
	"csvtest/models"
	"csvtest/repository"
)

func main() {
	studentRepo := repository.StudentRepository
	studentRepo.Print()

	student := models.Student{
		Name: "Yogesh",
		Age:  30,
	}

	id := studentRepo.Add(&student)

	println("Id: ", id)
	student2 := models.Student{
		Name: "Roshan",
		Age:  20,
	}

	id = studentRepo.Add(&student2)
	println("Id2: ", id)

	studentRepo.Print()

	// studentRepo.Remove(id)
	studentRepo.Update(id, &models.Student{
		Name: "Arjan Dhillon",
		Age:  23,
	})

}
