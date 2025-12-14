// Package koanf_parser_wrapper содержит обёртку над koanf.Parser,
// добавляющую шаг ResolveBindings перед возвратом мапы значений.
package koanf_parser_wrapper

import (
	"fmt"

	"github.com/knadh/koanf/v2"

	"github.com/rostislaved/cleanconfig/resolver"
)

// Wrap добавляет к koanf.Parser шаг ResolveBindings, чтобы до декодирования
// разворачивать узлы вида { "env": "NAME" } в их строковые значения.
func Wrap(parser koanf.Parser) koanf.Parser {
	if parser == nil {
		return nil
	}

	return &wrappedParser{
		parser: parser,
	}
}

type wrappedParser struct {
	parser koanf.Parser
}

func (w wrappedParser) Unmarshal(bytes []byte) (map[string]interface{}, error) {
	mp, err := w.parser.Unmarshal(bytes)
	if err != nil {
		return nil, err
	}

	mp, err = resolver.ResolveBindings(mp)
	if err != nil {
		return nil, fmt.Errorf("resolve bindings: %w", err)
	}

	return mp, nil
}

func (w wrappedParser) Marshal(m map[string]interface{}) ([]byte, error) {
	return w.parser.Marshal(m)
}
