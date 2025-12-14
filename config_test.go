package config

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type args struct {
	path string
}

type testCase[T any] struct {
	name       string
	args       args
	SetupFunc  func()
	wantConfig T
	wantErr    bool
}

// ---------- Bindings ----------

type testConfigBindings struct {
	Int      int
	String   string
	Bool     bool
	Duration time.Duration
}

//nolint:paralleltest // не совместим с t.Setenv
func TestReadYaml_Bindings(t *testing.T) {
	type tc = testCase[testConfigBindings]

	tests := []tc{
		{
			name: "valid config with bindings",
			args: args{path: "config_bindings.yaml"},
			SetupFunc: func() {
				t.Setenv("INT_VALUE", "   42 ") // также тестируется trim
				t.Setenv("STRING_VALUE", "secret-from-env")
				t.Setenv("BOOL_VALUE", "true")
				t.Setenv("DURATION_VALUE", "5s")
			},
			wantConfig: testConfigBindings{
				Int:      42,
				String:   "secret-from-env",
				Bool:     true,
				Duration: 5 * time.Second,
			},
			wantErr: false,
		},
		{
			name:       "missing env should fail",
			args:       args{path: "config_bindings_missing_env.yaml"},
			wantConfig: testConfigBindings{},
			wantErr:    true,
		},
		{
			name:       "config with bindings with unallowed keys should fail",
			args:       args{path: "config_bindings_unallowed_keys.yaml"},
			wantConfig: testConfigBindings{},
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join("testdata", tt.args.path)

			if tt.SetupFunc != nil {
				tt.SetupFunc()
			}

			gotConfig, err := ReadYaml[testConfigBindings](path)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ReadYaml() error = nil, want non-nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("ReadYaml() unexpected error = %v", err)
			}

			assertDeepEqual(t, gotConfig, tt.wantConfig)
		})
	}
}

// ---------- Mapstructure opts ----------

type testConfigMapStructure struct {
	Int1 *int
	Int2 int
}

//nolint:paralleltest // не совместим с t.Setenv
func TestReadYaml_MapstructureOpts(t *testing.T) {
	type tc = testCase[testConfigMapStructure]

	one := 1

	tests := []tc{
		{
			name: "ErrorUnused: true",
			args: args{path: "config_mapstructure_error_unused.yaml"},
			wantConfig: testConfigMapStructure{
				Int1: &one,
				Int2: 2,
			},
			wantErr: true,
		},
		{
			name: "ErrorUnset: true",
			args: args{path: "config_mapstructure_error_unset.yaml"},
			wantConfig: testConfigMapStructure{
				Int1: &one,
			},
			wantErr: true,
		},
		{
			name: "ErrorUnset: true on pointer, but allowed (no error expected)",
			args: args{path: "config_mapstructure_error_unset_pointer.yaml"},
			wantConfig: testConfigMapStructure{
				Int2: 2,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join("testdata", tt.args.path)

			if tt.SetupFunc != nil {
				tt.SetupFunc()
			}

			gotConfig, err := ReadYaml[testConfigMapStructure](path)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ReadYaml() error = nil, want non-nil; got cfg = %#v", gotConfig)
				}

				return
			}

			if err != nil {
				t.Fatalf("ReadYaml() unexpected error = %v", err)
			}

			assertDeepEqual(t, gotConfig, tt.wantConfig)
		})
	}
}

// ---------- Plain types ----------

type testConfig struct {
	Int       int
	Int8      int8
	Int16     int16
	Int32     int32
	Int64     int64
	Uint      uint
	Uint8     uint8
	Uint16    uint16
	Uint32    uint32
	Uint64    uint64
	Float32   float32
	Float64   float64
	String    string
	Bool      bool
	Byte      byte
	Rune      rune
	Pointer   *int
	Slice     []int
	Array     [3]string
	Map       map[string]int
	Channel   chan int
	Interface interface{}
	Function  func(int) string
	Time      time.Time
	Duration  time.Duration
	Struct    struct {
		Int int
	}
}

//nolint:paralleltest // not compatible with t.Setenv
func TestReadYaml(t *testing.T) {
	type tc = testCase[testConfig]

	ptrValue := 123

	tests := []tc{
		{
			name: "valid config with plain types",
			args: args{path: "config_plain_types.yaml"},
			wantConfig: testConfig{
				Int:   42,
				Int8:  -8,
				Int16: 1600,
				Int32: -32000,
				Int64: 6400000,

				Uint:   42,
				Uint8:  255,
				Uint16: 65535,
				Uint32: 4294967295,
				Uint64: 9223372036854775807,

				Float32: 3.14,
				Float64: 2.718281828,

				String: "secret-from-env",
				Bool:   true,
				Byte:   97,
				Rune:   1071,

				Pointer: &ptrValue,

				Slice: []int{1, 2, 3},

				Array: [3]string{"a", "b", "c"},

				Map: map[string]int{
					"key1": 10,
					"key2": 20,
				},

				Channel:   nil,
				Interface: "any value",
				Function:  nil,

				Time:     time.Date(2025, time.August, 25, 12, 34, 56, 0, time.UTC),
				Duration: 5 * time.Second,

				Struct: struct{ Int int }{Int: 42},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join("testdata", tt.args.path)

			if tt.SetupFunc != nil {
				tt.SetupFunc()
			}

			gotConfig, err := ReadYaml[testConfig](path)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ReadYaml() error = nil, want non-nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("ReadYaml() unexpected error = %v", err)
			}

			assertDeepEqual(t, gotConfig, tt.wantConfig)
		})
	}
}

// ---------- Helpers ----------

func assertDeepEqual[T any](t *testing.T, got, want T) {
	t.Helper()

	if reflect.DeepEqual(got, want) {
		return
	}

	t.Errorf("mismatch:\n  got:  %#v\n  want: %#v", got, want)
}
