package captcha

import "errors"

var ErrNotImplemented = errors.New("sat/captcha: not implemented")

type Solver interface {
	Solve(siteKey, pageURL string) (string, error)
}
