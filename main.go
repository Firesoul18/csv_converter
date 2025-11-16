package main

import (
	"csvtest/models"
	"csvtest/repository"
	"os"
)

func main() {
	studentRepo := repository.StudentRepository
	csvConverter := models.StudentSerializer
	studentRepo.Print()

	file, _ := os.Open("test.csv")
	studentRepo.LoadFromFile(file, &csvConverter)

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

	file2, _ := os.OpenFile("test.csv", os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0644)
	studentRepo.WriteToFile(file2, &csvConverter)

}
