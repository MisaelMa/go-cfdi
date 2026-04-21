package recursos

import "errors"

var ErrNotImplemented = errors.New("sat/recursos: not implemented")

type SatResources struct{}

func NewSatResources() *SatResources { return &SatResources{} }
func (s *SatResources) Fetch(url string) ([]byte, error) {
	_ = s
	_ = url
	return nil, ErrNotImplemented
}
