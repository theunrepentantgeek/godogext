package godogext

import (
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/rotisserie/eris"
)

func parameterExpression(parameter reflect.Type) (string, error) {
	switch parameter {
	case reflect.TypeFor[string](), reflect.TypeFor[time.Duration](), reflect.TypeFor[time.Time]():
		return `"([^"]*)"`, nil
	case reflect.TypeFor[int]():
		return `([+-]?[0-9]+)`, nil
	case reflect.TypeFor[float32](), reflect.TypeFor[float64]():
		return `([+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?)`, nil
	case reflect.TypeFor[bool]():
		return `((?i:true|false))`, nil
	default:
		return "", eris.Errorf("unsupported parameter type %s", parameter)
	}
}

func customParameter(parameter reflect.Type) bool {
	return parameter == reflect.TypeFor[bool]() ||
		parameter == reflect.TypeFor[time.Duration]() ||
		parameter == reflect.TypeFor[time.Time]()
}

func bindHandler(name string, handler reflect.Value) any {
	signature := handler.Type()
	inputs := make([]reflect.Type, signature.NumIn())
	adapt := false

	for i := range inputs {
		inputs[i] = signature.In(i)
		if customParameter(inputs[i]) {
			inputs[i] = reflect.TypeFor[string]()
			adapt = true
		}
	}

	if !adapt {
		return handler.Interface()
	}

	adapterType := reflect.FuncOf(inputs, []reflect.Type{reflect.TypeFor[error]()}, false)
	adapter := reflect.MakeFunc(adapterType, func(arguments []reflect.Value) []reflect.Value {
		if err := convertArguments(name, signature, arguments); err != nil {
			return []reflect.Value{reflect.ValueOf(err)}
		}

		results := handler.Call(arguments)
		if len(results) != 0 {
			return results
		}

		return []reflect.Value{reflect.Zero(reflect.TypeFor[error]())}
	})

	return adapter.Interface()
}

func convertArguments(
	name string,
	signature reflect.Type,
	arguments []reflect.Value,
) error {
	for i := range arguments {
		parameter := signature.In(i)
		if !customParameter(parameter) {
			continue
		}

		converted, err := convertParameter(parameter, arguments[i].String())
		if err != nil {
			return eris.Wrapf(err, "BDD method %s parameter %d (%s)", name, i+1, parameter)
		}

		arguments[i] = converted
	}

	return nil
}

func convertParameter(parameter reflect.Type, raw string) (reflect.Value, error) {
	var (
		value any
		err   error
	)

	switch parameter {
	case reflect.TypeFor[bool]():
		value, err = strconv.ParseBool(strings.ToLower(raw))
	case reflect.TypeFor[time.Duration]():
		value, err = time.ParseDuration(raw)
	case reflect.TypeFor[time.Time]():
		value, err = time.Parse(time.RFC3339Nano, raw)
	default:
		return reflect.Value{}, eris.Errorf("unsupported conversion type %s", parameter)
	}

	if err != nil {
		return reflect.Value{}, eris.Wrap(err, "parse step argument")
	}

	return reflect.ValueOf(value), nil
}
