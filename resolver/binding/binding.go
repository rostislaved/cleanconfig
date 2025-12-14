// Package binding описывает формат и разрешение binding-узлов,
// используемых при подстановках (например, env и параметр trim).
package binding

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type binding struct {
	Env  string
	Trim *bool
}

const (
	env  = "env"
	trim = "trim"
)

func HasBindingKeys(bindingMap map[string]interface{}) bool {
	for _, source := range []string{env} {
		_, ok := bindingMap[source]
		if ok {
			return true
		}
	}

	return false
}

func New(m map[string]interface{}) (binding, error) {
	b := binding{}
	unallowedKeys := make([]string, 0)

	for key, v := range m {
		switch key {
		case env:
			s, ok := v.(string)
			if !ok {
				return binding{}, fmt.Errorf("binding.%s must be a string, got %T", env, v)
			}

			b.Env = s
		case trim:
			bval, ok := v.(bool)
			if !ok {
				return binding{}, fmt.Errorf("binding.%s must be a bool, got %T", trim, v)
			}

			b.Trim = &bval
		default:
			unallowedKeys = append(unallowedKeys, key)
		}
	}

	if len(unallowedKeys) > 0 {
		return binding{}, fmt.Errorf("binding map has unallowed keys: %v", unallowedKeys)
	}

	return b, nil
}

func (b binding) Resolve() (string, error) {
	if b.Env == "" {
		return "", errors.New("no source in binding")
	}

	value, found := os.LookupEnv(b.Env)
	if !found {
		return "", fmt.Errorf("env [%s] not set", b.Env)
	}

	if b.shouldTrim() {
		value = strings.TrimSpace(value)
	}

	return value, nil
}

func (b binding) shouldTrim() bool {
	if b.Trim == nil {
		return true
	}

	return *b.Trim
}
