package repository

import (
	"csvtest/models"
)

var StudentRepository Repository[models.Student] = RepositoryImpl[models.Student]{
	Data:   make(map[string]*models.Student),
	Fields: models.StudentFields,
}
