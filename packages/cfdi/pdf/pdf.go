package pdf

import "errors"

var ErrNotImplemented = errors.New("cfdi/pdf: not implemented")

const PDFVersion = "1.0"

type Generator struct{}

func NewGenerator() *Generator { return &Generator{} }
func (g *Generator) Render(interface{}) ([]byte, error) { return nil, ErrNotImplemented }
