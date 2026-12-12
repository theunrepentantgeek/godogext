// Package godogext registers named driver methods as Godog steps.
package godogext

import (
	"reflect"

	"github.com/cucumber/godog"
	"github.com/rotisserie/eris"
)

type definition struct {
	keyword    string
	expression string
	handler    any
}

// Register binds a driver's Given, When and Then methods to generated steps.
// Each method's prefix restricts matching to the corresponding Gherkin keyword.
// Validation finishes before any methods are registered.
func Register(ctx *godog.ScenarioContext, driver any) error {
	if ctx == nil {
		return eris.New("register BDD steps: scenario context must not be nil")
	}

	value := reflect.ValueOf(driver)
	if !value.IsValid() || value.Kind() != reflect.Pointer || value.IsNil() ||
		value.Type().Elem().Kind() != reflect.Struct {
		return eris.New("register BDD steps: driver must be a non-nil pointer to a struct")
	}

	definitions, err := discover(value)
	if err != nil {
		return err
	}

	registrations := map[string]func(any, any){
		"Given": ctx.Given,
		"When":  ctx.When,
		"Then":  ctx.Then,
	}
	for _, step := range definitions {
		registrations[step.keyword](step.expression, step.handler)
	}

	return nil
}

func discover(value reflect.Value) ([]definition, error) {
	type stepKey struct {
		keyword    string
		expression string
	}

	definitions := make([]definition, 0, value.Type().NumMethod())
	methods := make(map[stepKey]string)

	for method := range value.Type().NumMethod() {
		name := value.Type().Method(method).Name

		words, ok := stepWords(name)
		if !ok {
			continue
		}

		step, err := compileDefinition(name, words, value.Method(method))
		if err != nil {
			return nil, eris.Wrapf(err, "register BDD method %s", name)
		}

		key := stepKey{keyword: step.keyword, expression: step.expression}
		if previous, exists := methods[key]; exists {
			return nil, eris.Errorf("register BDD methods %s and %s: duplicate expression %s",
				previous, name, step.expression)
		}

		methods[key] = name

		definitions = append(definitions, step)
	}

	if len(definitions) == 0 {
		return nil, eris.New("register BDD driver: no step methods found")
	}

	return definitions, nil
}

func compileDefinition(
	name string,
	words []string,
	handler reflect.Value,
) (definition, error) {
	if len(words) < 2 {
		return definition{}, eris.New("step name must not be empty")
	}

	if err := validateSignature(handler.Type()); err != nil {
		return definition{}, err
	}

	expr, err := expression(words[1:], handler.Type())
	if err != nil {
		return definition{}, err
	}

	return definition{keyword: words[0], expression: expr, handler: bindHandler(name, handler)}, nil
}

func validateSignature(signature reflect.Type) error {
	if signature.IsVariadic() {
		return eris.New("variadic step methods are unsupported")
	}

	if signature.NumOut() > 1 ||
		(signature.NumOut() == 1 && signature.Out(0) != reflect.TypeFor[error]()) {
		return eris.New("step method must return nothing or error")
	}

	return nil
}
