package repository

import (
	"bufio"
	"csvtest/csvserializer"
	"csvtest/errors"
	"fmt"
	"os"
	"strings"

	"github.com/google/uuid"
)

type Repository[T fmt.Stringer] interface {
	Add(*T) string
	Remove(string) error
	Update(string, *T)
	Print()
	WriteToFile(*os.File, *csvserializer.CsvSerializerImpl[T]) error
	LoadFromFile(*os.File, *csvserializer.CsvSerializerImpl[T]) error
}

type RepositoryImpl[T fmt.Stringer] struct {
	Data   map[string]*T
	Fields []string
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

func (ri RepositoryImpl[T]) LoadFromFile(file *os.File, csv *csvserializer.CsvSerializerImpl[T]) error {
	scanner := bufio.NewScanner(file)
	first := false
	for scanner.Scan() {
		line := scanner.Text()

		if !first {
			first = true
			continue
		}
		val := csv.New()
		err := csv.BuildFromString(val, line)
		if err != nil {
			return err
		}
		ri.Add(val)
	}

	return file.Close()

}

func (ri RepositoryImpl[T]) WriteToFile(file *os.File, csv *csvserializer.CsvSerializerImpl[T]) error {

	writer := bufio.NewWriter(file)
	print("C1")
	writer.WriteString(strings.Join(ri.Fields, ",") + "\n")
	for _, value := range ri.Data {
		print("SS")
		writer.WriteString((*value).String() + "\n")
	}
	print("C2")

	writer.Flush()
	print("C3")
	return file.Close()
}
