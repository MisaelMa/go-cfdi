package csd

import "errors"

var ErrNotImplemented = errors.New("cfdi/csd: not implemented")

type Certificate struct{}
type PrivateKey struct{}
type Credential struct{}

func NewCredentialFromFiles(cerPath, keyPath, password string) (*Credential, error) {
	_, _, _ = cerPath, keyPath, password
	return nil, ErrNotImplemented
}

func SetMode(s string) { _ = s }
func GetMode() string { return "" }
