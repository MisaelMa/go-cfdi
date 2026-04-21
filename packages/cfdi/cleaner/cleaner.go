package cleaner

import "errors"

var ErrNotImplemented = errors.New("cfdi/cleaner: not implemented")

type CfdiCleaner struct{}

func NewCfdiCleaner() *CfdiCleaner { return &CfdiCleaner{} }

func (c *CfdiCleaner) Clean(xml string) (string, error) {
	_ = xml
	return "", ErrNotImplemented
}

func (c *CfdiCleaner) CleanFile(path string) (string, error) {
	_ = path
	return "", ErrNotImplemented
}
