package diot

import "errors"

var ErrNotImplemented = errors.New("sat/diot: not implemented")

type Builder struct{}

func NewBuilder() *Builder { return &Builder{} }
func (b *Builder) Build() ([]byte, error) { return nil, ErrNotImplemented }
