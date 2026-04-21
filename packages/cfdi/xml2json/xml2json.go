package xml2json

import "errors"

var ErrNotImplemented = errors.New("cfdi/xml2json: not implemented")

type XmlToJson struct{}

func (x *XmlToJson) Convert(xml string) (string, error) {
	_ = xml
	return "", ErrNotImplemented
}
