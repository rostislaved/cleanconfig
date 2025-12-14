package cleanconfig

import (
	"github.com/go-viper/mapstructure/v2"
)

type Option func(*Config)

// Enable - включает\отключает чтение этого источника. По умолчанию true.
func Enable(v bool) Option {
	return func(c *Config) {
		c.Enable = &v
	}
}

// AllowUnset — ослабляет требования к заполненности структуры:
// допускает отсутствие обязательных (не pointer) полей без ошибки.
// Технически устанавливает ErrorUnset = false в DecoderConfig.
func AllowUnset() Option {
	return func(c *Config) {
		var decoderConfig mapstructure.DecoderConfig

		if c.DecoderConfig != nil {
			decoderConfig = *c.DecoderConfig
		} else {
			decoderConfig = DefaultDecoderConfig
		}

		decoderConfig.ErrorUnset = false

		c.DecoderConfig = &decoderConfig
	}
}

// WithDecoderConfig — полностью переопределяет DecoderConfig для источника.
func WithDecoderConfig(dc mapstructure.DecoderConfig) Option {
	return func(c *Config) {
		decoderConfig := dc

		c.DecoderConfig = &decoderConfig
	}
}
