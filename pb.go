package protovalid

import (
	"errors"
)

var ErrUnavailable = errors.New("not implements protovalid.Message")

func Validate(message interface{}) error {
	v, ok := message.(Message)
	if !ok {
		return ErrUnavailable
	}
	return v.Validate()
}

func Fix(message interface{}) error {
	v, ok := message.(Message)
	if !ok {
		return ErrUnavailable
	}
	v.Fix()
	return nil
}
