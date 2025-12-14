package cleanconfig

import (
	"github.com/knadh/koanf/v2"
)

// Reader последовательно применяет несколько источников конфигурации.
// Поздние источники перекрывают ранние на уровне полей структур.
type Reader[T any] struct {
	configs []Config
}

func NewReader[T any]() *Reader[T] {
	return &Reader[T]{}
}

func (r *Reader[T]) Add(parser koanf.Parser, provider koanf.Provider, opts ...Option) *Reader[T] {
	c := Config{
		Provider: provider,
		Parser:   parser,
	}

	for _, opt := range opts {
		if opt == nil {
			continue
		}

		opt(&c)
	}

	r.configs = append(r.configs, c)

	return r
}

// Read читает и декодирует конфигурацию, последовательно применяя все источники.
// Поздние источники перезаписывают значения полей, заданные ранними.
func (r *Reader[T]) Read() (config T, err error) {
	var zero T

	for _, c := range r.configs {
		err = read[T](&config, c)
		if err != nil {
			return zero, err
		}
	}

	return config, nil
}
