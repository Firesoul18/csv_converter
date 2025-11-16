package models

import (
	"csvtest/csvserializer"
	"csvtest/errors"
	"fmt"
	"strconv"
	"strings"
)

func (s Student) String() string {
	return fmt.Sprintf("%s,%d", s.Name, s.Age)
}

type Student struct {
	Name string
	Age  int8
}

var StudentFields []string = []string{"Name", "Age"}

var StudentSerializer csvserializer.CsvSerializerImpl[Student] = csvserializer.CsvSerializerImpl[Student]{
	New: func() *Student {
		return &Student{}
	},
	Fields: StudentFields,
	ToString: func(s *Student) (string, error) {
		if s.Name == "" || s.Age < 1 {
			return "", &errors.EmptyFieldError{Code: 1, Message: fmt.Sprintf("Incorrect Fields Values: %s, %d", s.Name, s.Age)}
		}
		return fmt.Sprintf("%s,%d", s.Name, s.Age), nil
	},
	BuildFromString: func(s1 *Student, s2 string) error {
		arr := strings.FieldsFunc(s2, func(r rune) bool { return r == ',' })
		if len(arr) < 2 {
			return &errors.NotEnoughValuesError{Code: 2, Message: fmt.Sprintln("Incorrect Fields Values in: ", arr)}
		}

		age, error := strconv.Atoi(arr[1])
		if error != nil {
			return &errors.NotEnoughValuesError{Code: 2, Message: fmt.Sprintln("Incorrect Fields Values in: ", arr, error)}
		}

		s1.Age = int8(age)
		s1.Name = arr[0]

		return nil
	},
}
