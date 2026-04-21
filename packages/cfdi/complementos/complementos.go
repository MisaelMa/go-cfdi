package complementos

import "errors"

var ErrNotImplemented = errors.New("cfdi/complementos: not implemented")

// ComplementoTag names CFDI 4.0 complement roots (see cfdi-node complementos).
type ComplementoTag string
