package openssl

import "errors"

var ErrNotImplemented = errors.New("clir/openssl: not implemented")

func DecryptPKCS8(der []byte, password string) ([]byte, error) {
	_, _ = der, password
	return nil, ErrNotImplemented
}
