package designs

import "errors"

var ErrNotImplemented = errors.New("cfdi/designs: not implemented")

type PDF117 struct{}

func (PDF117) Render(interface{}) ([]byte, error) { return nil, ErrNotImplemented }
