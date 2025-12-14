// Package resolver выполняет подстановку значений (bindings) в разобранном конфиге.
// Например, узел { "env": "NAME" } заменяется значением переменной окружения NAME.
// Пакет не занимается чтением/декодированием — только подстановкой значений.
package resolver

import (
	"errors"

	"github.com/rostislaved/cleanconfig/resolver/binding"
)

// ResolveBindings выполняет подстановку значений в дереве конфига.
// Узлы вида { "env": "NAME" } заменяются строковыми значениями из переменных окружения.
func ResolveBindings(rawConfig interface{}) (map[string]interface{}, error) {
	normalizedConfig, err := resolveBindings(rawConfig)
	if err != nil {
		return nil, err
	}

	pm, ok := normalizedConfig.(map[string]interface{})
	if !ok {
		return nil, errors.New("config root is not a map")
	}

	return pm, nil
}

// resolveBindings рекурсивно обходит мапу/слайс и разворачивает binding-узлы.
func resolveBindings(rawConfig interface{}) (interface{}, error) {
	switch node := rawConfig.(type) {
	case map[string]interface{}:
		if binding.HasBindingKeys(node) {
			binding, err := binding.New(node)
			if err != nil {
				return nil, err
			}

			val, err := binding.Resolve()
			if err != nil {
				return nil, err
			}

			return val, nil
		}

		return resolveBindingsMap(node)
	case []interface{}:
		return resolveBindingsSlice(node)
	default:
		// скаляр или nil — возвращаем как есть
		return rawConfig, nil
	}
}

func resolveBindingsMap(m map[string]interface{}) (interface{}, error) {
	var errs []error

	for key, value := range m {
		normalizedValue, err := resolveBindings(value)
		if err != nil {
			errs = append(errs, err)
		}

		m[key] = normalizedValue
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	return m, nil
}

func resolveBindingsSlice(slice []interface{}) (interface{}, error) {
	var errs []error

	for i, item := range slice {
		normalizedItem, err := resolveBindings(item)
		if err != nil {
			errs = append(errs, err)
		}

		slice[i] = normalizedItem
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	return slice, nil
}
