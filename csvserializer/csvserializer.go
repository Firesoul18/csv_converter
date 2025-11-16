package csvserializer

import "fmt"

type CsvSerializer[T fmt.Stringer] interface {
	Serialize(*T) (string, error)
	Deserialize(string) (*T, error)
}

type CsvSerializerImpl[T fmt.Stringer] struct {
	Fields          []string
	New             func() *T
	ToString        func(*T) (string, error)
	BuildFromString func(*T, string) error
}

func (csri CsvSerializerImpl[T]) Serialize(model *T) (string, error) {
	return csri.ToString(model)
}

func (csri CsvSerializerImpl[T]) Deserialize(s string) (*T, error) {
	obj := csri.New()
	if err := csri.BuildFromString(obj, s); err != nil {
		return nil, err
	}
	return obj, nil
}
