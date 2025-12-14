package resolver

import (
	"go/constant"
	"reflect"
	"testing"
	"time"
)

var ptr = 123

var plainTypesMap = map[string]any{
	constant.Int.String():    int(42),
	"Int8":                   int8(-8),
	"Int16":                  int16(1600),
	"Int32":                  int32(-32000),
	"Int64":                  int64(6400000),
	"Uint":                   uint(42),
	"Uint8":                  uint8(255),
	"Uint16":                 uint16(65535),
	"Uint32":                 uint32(4294967295),
	"Uint64":                 uint64(9223372036854775807),
	"Float32":                float32(3.14),
	"Float64":                float64(2.718281828),
	constant.String.String(): "secret-from-env",
	constant.Bool.String():   true,
	"Byte":                   byte(97),
	"Rune":                   rune(1071),

	"Pointer": &ptr,

	"Slice": []int{1, 2, 3},
	"Array": [3]string{"a", "b", "c"},
	"Map": map[string]int{
		"key1": 10,
		"key2": 20,
	},

	"Channel":   nil,
	"Function":  nil,
	"Interface": "any value",

	"Time":     time.Date(2025, time.August, 25, 12, 34, 56, 0, time.UTC),
	"Duration": 5 * time.Second,

	"Struct": map[string]any{
		constant.Int.String(): 42,
	},
}

//nolint:paralleltest // используем t.Setenv
func TestResolveBindings(t *testing.T) {
	type testCase struct {
		name      string
		input     any
		setup     func(t *testing.T)
		wantValue any
		wantErr   bool
	}

	tests := []testCase{
		{
			name:      "plain types",
			input:     plainTypesMap,
			wantValue: plainTypesMap,
			wantErr:   false,
		},
		{
			name: "valid config with bindings",
			input: map[string]any{
				constant.Int.String():    map[string]any{"env": "INT_VALUE"},
				constant.String.String(): map[string]any{"env": "STRING_VALUE"},
				constant.Bool.String():   map[string]any{"env": "BOOL_VALUE"},
				"Duration":               map[string]any{"env": "DURATION_VALUE"},
			},
			setup: func(t *testing.T) {
				t.Helper()

				t.Setenv("INT_VALUE", "   42 ")
				t.Setenv("STRING_VALUE", "secret-from-env")
				t.Setenv("BOOL_VALUE", "true")
				t.Setenv("DURATION_VALUE", "5s")
			},
			wantValue: map[string]any{
				constant.Int.String():    "42",
				constant.String.String(): "secret-from-env",
				constant.Bool.String():   "true",
				"Duration":               "5s",
			},
			wantErr: false,
		},
		{
			name: "missing env should fail",
			input: map[string]any{
				constant.Int.String(): map[string]any{"env": "INT_VALUE"},
				"Int8":                map[string]any{"env": "INT8_VALUE"},
			},
			wantValue: nil,
			wantErr:   true,
		},
		{
			name: "config with bindings with unallowed keys should fail",
			input: map[string]any{
				"Int1": map[string]any{"env": "INT_VALUE", "key1": "value1"},
				"Int2": map[string]any{"env": "INT_VALUE", "key2": "value3"},
				"Int3": map[string]any{"env": "INT_VALUE", "key3": "value3"},
			},
			wantValue: nil,
			wantErr:   true,
		},
		{
			name: "binding with trim=false preserves spaces",
			input: map[string]any{
				constant.String.String(): map[string]any{"env": "STRING_VALUE", "trim": false},
			},
			setup: func(t *testing.T) {
				t.Helper()

				// Значение с пробелами по краям; при trim=false они должны сохраниться.
				t.Setenv("STRING_VALUE", "   spaced   ")
			},
			// ResolveBindings возвращает строки (до mapstructure), поэтому ожидаем строку с пробелами.
			wantValue: map[string]any{
				constant.String.String(): "   spaced   ",
			},
			wantErr: false,
		},
		{
			name: "binding with trim wrong type should fail",
			input: map[string]any{
				constant.String.String(): map[string]any{"env": "STRING_VALUE", "trim": "no"},
			},
			setup: func(t *testing.T) {
				t.Helper()

				t.Setenv("STRING_VALUE", "value")
			},
			wantValue: nil,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				tt.setup(t)
			}

			got, err := resolveBindings(tt.input)
			if err != nil {
				if !tt.wantErr {
					t.Fatalf("resolveBindings() error = %v, wantErr %v", err, tt.wantErr)
				}

				return
			}

			if tt.wantErr {
				t.Fatalf("resolveBindings() error = nil, wantErr %v", tt.wantErr)
			}

			if !reflect.DeepEqual(got, tt.wantValue) {
				t.Errorf("resolveBindings() got = %#v, want %#v", got, tt.wantValue)
			}
		})
	}
}
