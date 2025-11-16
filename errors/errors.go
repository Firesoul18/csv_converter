package errors

import "fmt"

type CustomError struct {
	Code    int
	Message string
}

type EmptyFieldError CustomError
type NotEnoughValuesError CustomError
type ValueNotFoundError CustomError

func (e *EmptyFieldError) Error() string {
	return fmt.Sprintf("Error Code %d: %s", e.Code, e.Message)
}

func (e *NotEnoughValuesError) Error() string {
	return fmt.Sprintf("Error Code %d: %s", e.Code, e.Message)
}

func (e *ValueNotFoundError) Error() string {
	return fmt.Sprintf("Error Code %d: %s", e.Code, e.Message)
}
