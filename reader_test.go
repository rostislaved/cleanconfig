package cleanconfig

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
)

type readerMergeConfig struct {
	A int
	B string
}

// Проверяем, что Reader применяет конфиги по порядку Add (позже — перекрывают ранние).
func TestReader_Read_MergeOrder(t *testing.T) {
	t.Parallel()

	config, err := NewReader[readerMergeConfig]().
		Add(yaml.Parser(), file.Provider(filepath.Join("testdata", "config_multiple_1.yaml"))).
		Add(yaml.Parser(), file.Provider(filepath.Join("testdata", "config_multiple_2.yaml")), AllowUnset()).
		Read()
	if err != nil {
		t.Fatalf("Reader.Read() unexpected error = %v", err)
	}

	want := readerMergeConfig{
		A: 2,     // переопределено из второго файла
		B: "one", // пришло из первого файла и не было переопределено
	}

	if !reflect.DeepEqual(config, want) {
		t.Errorf("Reader.Read() mismatch:\n  config:  %#v\n  want: %#v", config, want)
	}
}
