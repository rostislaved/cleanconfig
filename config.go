package cleanconfig

import (
	"github.com/go-viper/mapstructure/v2"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	koanf_parser_wrapper "github.com/rostislaved/cleanconfig/koanf-parser-wrapper"
)

// ReadYaml загружает конфигурацию из YAML-файла по пути path и декодирует её в T. Применяются env-binding'и.
func ReadYaml[T any](path string) (config T, err error) {
	err = read(
		&config,
		Config{
			Provider: file.Provider(path),
			Parser:   yaml.Parser(),
		},
	)
	if err != nil {
		var zero T

		return zero, err
	}

	return config, nil
}

func Read[T any](libconfig Config) (config T, err error) {
	err = read(&config, libconfig)
	if err != nil {
		var zero T

		return zero, err
	}

	return config, nil
}

func read[T any](config *T, libconfig Config) (err error) {
	if libconfig.Enable != nil {
		disable := !*libconfig.Enable
		if disable {
			return nil
		}
	}

	k := koanf.New(".")

	err = k.Load(libconfig.Provider, koanf_parser_wrapper.Wrap(libconfig.Parser))
	if err != nil {
		return err
	}

	decoderConfig := libconfig.DecoderConfig

	if decoderConfig == nil {
		decoderConfig = &DefaultDecoderConfig
	}

	err = k.UnmarshalWithConf(
		"",
		config,
		koanf.UnmarshalConf{DecoderConfig: decoderConfig},
	)
	if err != nil {
		return err
	}

	return nil
}

// Config описывает источник и правила декодирования конфигурации.
// Provider/Parser — откуда и как читать, Enable — условное включение,
// DecoderConfig — полная настройка mapstructure для данного источника.
type Config struct {
	Provider      koanf.Provider
	Parser        koanf.Parser
	Enable        *bool
	DecoderConfig *mapstructure.DecoderConfig
}

// DefaultDecoderConfig — значения по умолчанию для декодера mapstructure.
// Используются, если DecoderConfig не был задан явно.
var DefaultDecoderConfig = mapstructure.DecoderConfig{
	ErrorUnused:       true,
	ErrorUnset:        true,
	AllowUnsetPointer: true,
	DecodeHook: mapstructure.ComposeDecodeHookFunc(
		mapstructure.StringToTimeDurationHookFunc(),
		TextUnmarshalerHookFunc(),
	),
	Metadata:         nil,
	WeaklyTypedInput: true,
}
