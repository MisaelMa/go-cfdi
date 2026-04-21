package utils

import "errors"

var ErrNotImplemented = errors.New("cfdi/utils: not implemented")

func NumbersToLetter(n float64) (string, error) {
	_ = n
	return "", ErrNotImplemented
}
