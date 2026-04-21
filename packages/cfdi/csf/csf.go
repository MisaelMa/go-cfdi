package csf

import "errors"

var ErrNotImplemented = errors.New("cfdi/csf: not implemented")

// ParseConstanciaPDF extracts CSF fields from a constancia PDF (stub).
func ParseConstanciaPDF(path string) (map[string]string, error) {
	_ = path
	return nil, ErrNotImplemented
}
