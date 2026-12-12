package godogext

import (
	"bytes"
	"errors"
	"testing"
	"testing/fstest"

	. "github.com/onsi/gomega"

	"github.com/cucumber/godog"
)

func TestRegisterExecutesNamedMethods(t *testing.T) {
	t.Parallel()

	tests := map[string]struct{ steps string }{
		"sentence case": {steps: `
      Given a clean repository
      When I inspect the selection
      Then the selection is ready`},
		"title case": {steps: `
      Given A Clean Repository
      When I Inspect The Selection
      Then The Selection Is Ready`},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			feature := "Feature: Registration\n  Scenario: Execute methods\n" + tc.steps
			status, output := runFeature(t, &basicDriver{}, feature)

			g := NewWithT(t)
			g.Expect(status).To(Equal(0), output)
		})
	}
}

func TestRegisterRejectsMismatchedKeywords(t *testing.T) {
	t.Parallel()

	tests := map[string]struct{ step string }{
		"given as when": {step: "When a clean repository"},
		"given as then": {step: "Then a clean repository"},
		"when as given": {step: "Given I inspect the selection"},
		"when as then":  {step: "Then I inspect the selection"},
		"then as given": {step: "Given the selection is ready"},
		"then as when":  {step: "When the selection is ready"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			feature := `Feature: Step keywords
  Scenario: Method prefixes restrict step matching
    Given a clean repository
    When I inspect the selection
    ` + tc.step
			status, output := runFeature(t, &basicDriver{}, feature)

			g := NewWithT(t)
			g.Expect(status).NotTo(Equal(0))

			g.Expect(output).To(ContainSubstring("undefined"))
		})
	}
}

type basicDriver struct {
	clean     bool
	inspected bool
}

func (d *basicDriver) GivenACleanRepository() error {
	d.clean = true

	return nil
}

func (d *basicDriver) WhenIInspectTheSelection() {
	d.inspected = d.clean
}

func (d *basicDriver) ThenTheSelectionIsReady() error {
	if !d.inspected {
		return errors.New("selection was not inspected in a clean repository")
	}

	return nil
}

func (*basicDriver) Helper() {
	panic("non-step helper invoked")
}

func (*basicDriver) GivenishHelper(_ []string) {
	panic("partial keyword prefix treated as a step")
}

func TestRegisterPreservesLiteralArticlesWithoutParameters(t *testing.T) {
	t.Parallel()

	status, output := runFeature(t, &articleDriver{}, `Feature: Literal articles
  Scenario: Articles do not introduce captures without parameters
    Given an empty repository
    Then I see a
    Then I see an
`)

	g := NewWithT(t)
	g.Expect(status).To(Equal(0), output)
}

type articleDriver struct{}

func (*articleDriver) GivenAnEmptyRepository() {}
func (*articleDriver) ThenISeeA()              {}
func (*articleDriver) ThenISeeAn()             {}

func TestRegisterRejectsInvalidDriver(t *testing.T) {
	t.Parallel()

	var typedNil *basicDriver

	number := 1
	tests := map[string]struct {
		driver any
		want   string
	}{
		"nil interface":      {driver: nil, want: "driver"},
		"typed nil":          {driver: typedNil, want: "driver"},
		"value":              {driver: basicDriver{}, want: "driver"},
		"pointer to integer": {driver: &number, want: "driver"},
		"no steps":           {driver: &struct{}{}, want: "no step methods"},
		"empty body":         {driver: &emptyBodyDriver{}, want: "Given"},
		"variadic":           {driver: &variadicDriver{}, want: "GivenSomeValues"},
		"return type":        {driver: &invalidReturnDriver{}, want: "ThenInvalid"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var err error

			g := NewWithT(t)
			g.Expect(func() {
				err = Register(&godog.ScenarioContext{}, tc.driver)
			}).NotTo(Panic())

			g.Expect(err).To(MatchError(ContainSubstring(tc.want)))
		})
	}
}

func TestRegisterRejectsNilContext(t *testing.T) {
	t.Parallel()

	var err error

	g := NewWithT(t)
	g.Expect(func() {
		err = Register(nil, &basicDriver{})
	}).NotTo(Panic())

	g.Expect(err).To(MatchError(ContainSubstring("context")))
}

type emptyBodyDriver struct{}

func (*emptyBodyDriver) Given() {}

type variadicDriver struct{}

func (*variadicDriver) GivenSomeValues(_ ...string) {}

type invalidReturnDriver struct{}

func (*invalidReturnDriver) GivenAValidStep()    {}
func (*invalidReturnDriver) ThenInvalid() string { return "invalid" }

func TestRegisterAllowsIdenticalExpressionsAcrossKeywords(t *testing.T) {
	t.Parallel()

	driver := &keywordDriver{}
	status, output := runFeature(t, driver, `Feature: Keyword-specific expressions
  Scenario: Identical text invokes the matching keyword's method
    Given the selection is ready
    When the selection is ready
    Then the selection is ready
`)

	g := NewWithT(t)
	g.Expect(status).To(Equal(0), output)

	g.Expect(driver.calls).To(Equal([]string{"Given", "When", "Then"}))
}

type keywordDriver struct{ calls []string }

func (d *keywordDriver) GivenTheSelectionIsReady() {
	d.calls = append(d.calls, "Given")
}

func (d *keywordDriver) WhenTheSelectionIsReady() {
	d.calls = append(d.calls, "When")
}

func (d *keywordDriver) ThenTheSelectionIsReady() {
	d.calls = append(d.calls, "Then")
}

func TestRegisterRejectsDuplicateExpressionsWithinKeyword(t *testing.T) {
	t.Parallel()

	var err error

	g := NewWithT(t)
	g.Expect(func() {
		err = Register(&godog.ScenarioContext{}, &duplicateDriver{})
	}).NotTo(Panic())

	g.Expect(err).To(MatchError(And(
		ContainSubstring("duplicate"),
		ContainSubstring("GivenAValue"),
		ContainSubstring("GivenAnValue"),
	)))
}

type duplicateDriver struct{}

func (*duplicateDriver) GivenAValue(_ string)  {}
func (*duplicateDriver) GivenAnValue(_ string) {}

func TestRegisterDoesNotPartiallyRegister(t *testing.T) {
	t.Parallel()

	var registrationErr error

	status, output := runSuite(t, func(ctx *godog.ScenarioContext) {
		g := NewWithT(t)
		g.Expect(func() {
			registrationErr = Register(ctx, &invalidReturnDriver{})
		}).NotTo(Panic())
	}, `Feature: Atomic validation
  Scenario: Invalid later method leaves no registrations
    Given a valid step
`)

	g := NewWithT(t)
	g.Expect(registrationErr).To(HaveOccurred())
	g.Expect(status).NotTo(Equal(0))

	g.Expect(output).To(ContainSubstring("undefined"))
}

func TestRegisterPropagatesDriverErrors(t *testing.T) {
	t.Parallel()

	status, output := runFeature(t, &failingDriver{}, `Feature: Errors
  Scenario: Driver failure remains visible
    Then it fails
`)

	g := NewWithT(t)
	g.Expect(status).NotTo(Equal(0))

	g.Expect(output).To(ContainSubstring("driver sentinel"))
}

type failingDriver struct{}

func (*failingDriver) ThenItFails() error { return errors.New("driver sentinel") }

func TestRegisterRejectsInvalidParameters(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		driver any
		method string
		reason string
	}{
		"missing marker": {
			driver: &missingMarkerDriver{},
			method: "ThenItFails",
			reason: "marker count",
		},
		"extra marker": {
			driver: &extraMarkerDriver{},
			method: "ThenItHasAValueAndAnError",
			reason: "marker count",
		},
		"dangling article": {
			driver: &danglingArticleDriver{},
			method: "ThenItHasA",
			reason: "dangling article",
		},
		"unsupported type": {
			driver: &unsupportedDriver{},
			method: "ThenItHasAValue",
			reason: "parameter 1",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := Register(&godog.ScenarioContext{}, tc.driver)

			g := NewWithT(t)
			g.Expect(err).To(MatchError(And(ContainSubstring(tc.method), ContainSubstring(tc.reason))))
		})
	}
}

type missingMarkerDriver struct{}

func (*missingMarkerDriver) ThenItFails(_ string) {}

type extraMarkerDriver struct{}

func (*extraMarkerDriver) ThenItHasAValueAndAnError(_ string) {}

type danglingArticleDriver struct{}

func (*danglingArticleDriver) ThenItHasA(_ string) {}

type unsupportedDriver struct{}

func (*unsupportedDriver) ThenItHasAValue(_ []string) {}

func runFeature(
	t *testing.T,
	driver any,
	feature string,
) (int, string) {
	t.Helper()

	return runSuite(t, func(ctx *godog.ScenarioContext) {
		g := NewWithT(t)
		g.Expect(Register(ctx, driver)).To(Succeed())
	}, feature)
}

func runSuite(
	t *testing.T,
	initialize func(*godog.ScenarioContext),
	feature string,
) (int, string) {
	t.Helper()

	var output bytes.Buffer

	suite := godog.TestSuite{
		Name:                t.Name(),
		ScenarioInitializer: initialize,
		Options: &godog.Options{
			Format: "pretty",
			Paths:  []string{"test.feature"},
			FS: fstest.MapFS{
				"test.feature": &fstest.MapFile{Data: []byte(feature)},
			},
			Output: &output,
			Strict: true,
		},
	}

	status := suite.Run()

	return status, output.String()
}
