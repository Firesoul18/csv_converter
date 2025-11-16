package repository

import (
	"csvtest/errors"
	"fmt"

	"github.com/google/uuid"
)

type Repository[T fmt.Stringer] interface {
	Add(*T) string
	Remove(string) error
	Update(string, *T)
	Print()
	// WriteToFile() error
	// LoadFromFile() error
}

type RepositoryImpl[T fmt.Stringer] struct {
	Data map[string]*T
}

func (ri RepositoryImpl[T]) Add(obj *T) string {
	uid := uuid.NewString()
	ri.Data[uid] = obj
	return uid
}

func (ri RepositoryImpl[T]) Remove(key string) error {
	_, ok := ri.Data[key]
	if !ok {
		return &errors.ValueNotFoundError{Code: 3, Message: "Value not found in the repository: " + key}
	}
	delete(ri.Data, key)
	return nil
}

func (ri RepositoryImpl[T]) Update(key string, obj *T) {
	ri.Data[key] = obj
}

func (ri RepositoryImpl[T]) Print() {
	for key, value := range ri.Data {
		println("Key: ", key, " Value: ", (*value).String())
	}
}
