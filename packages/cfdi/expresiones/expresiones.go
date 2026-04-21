package expresiones

import "errors"

var ErrNotImplemented = errors.New("cfdi/expresiones: not implemented")

type Transform struct{}

func (Transform) Apply(s string) (string, error) {
	_ = s
	return "", ErrNotImplemented
}
