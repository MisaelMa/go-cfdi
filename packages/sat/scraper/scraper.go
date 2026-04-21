package scraper

import "errors"

var ErrNotImplemented = errors.New("sat/scraper: not implemented")

type SatPortal struct{}

func NewSatPortal() *SatPortal { return &SatPortal{} }
func (s *SatPortal) Login(params interface{}) error {
	_ = s
	_ = params
	return ErrNotImplemented
}
