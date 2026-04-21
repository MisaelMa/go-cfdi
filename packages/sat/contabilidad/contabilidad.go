package contabilidad

import "errors"

var ErrNotImplemented = errors.New("sat/contabilidad: not implemented")

func BuildXMLReport(params interface{}) ([]byte, error) {
	_ = params
	return nil, ErrNotImplemented
}
