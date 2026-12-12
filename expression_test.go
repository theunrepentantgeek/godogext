package godogext

import (
	"fmt"
	"testing"

	. "github.com/onsi/gomega"

	"github.com/cucumber/godog"
)

func TestRegisterSupportsAllCapsAcronyms(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		literal string
		label   string
	}{
		"uppercase": {literal: "API", label: "URL"},
		"lowercase": {literal: "api", label: "url"},
		"mixed":     {literal: "aPi", label: "uRl"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			feature := fmt.Sprintf(`Feature: All-caps acronyms
  Scenario: Acronyms accept any capitalization without changing values
    Then the %s has %s "https://example.com/CaseSensitive"
`, tc.literal, tc.label)
			status, output := runFeature(t, &allCapsAcronymDriver{}, feature)

			g := NewWithT(t)
			g.Expect(status).To(Equal(0), output)
		})
	}
}

type allCapsAcronymDriver struct{}

func (*allCapsAcronymDriver) ThenTheAPIHasAURL(value string) error {
	if value != "https://example.com/CaseSensitive" {
		return fmt.Errorf("incorrect URL %q", value)
	}

	return nil
}

func TestRegisterProtectsAcronymLabelsAfterArticles(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		driver any
		step   string
	}{
		"An": {driver: &anAcronymDriver{}, step: `Given API "value"`},
		"A":  {driver: &aAcronymDriver{}, step: `Then API "value"`},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			feature := `Feature: Acronym article markers
  Scenario: Article markers preserve their complete acronym labels
    ` + tc.step
			status, output := runFeature(t, tc.driver, feature)

			g := NewWithT(t)
			g.Expect(status).To(Equal(0), output)
		})
	}
}

type anAcronymDriver struct{}

func (*anAcronymDriver) GivenAnAPI(value string) error {
	if value != "value" {
		return fmt.Errorf("incorrect API %q", value)
	}

	return nil
}

type aAcronymDriver struct{}

func (*aAcronymDriver) ThenAAPI(value string) error {
	if value != "value" {
		return fmt.Errorf("incorrect API %q", value)
	}

	return nil
}

func TestRegisterSupportsBareAcronyms(t *testing.T) {
	t.Parallel()

	tests := map[string]struct{ acronym string }{
		"uppercase": {acronym: "HTTPS"},
		"lowercase": {acronym: "https"},
		"mixed":     {acronym: "hTtPs"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			feature := fmt.Sprintf(`Feature: Bare acronyms
  Scenario: Acronyms without a leading A need no protection
    Then %s is used to download a file
`, tc.acronym)
			status, output := runFeature(t, &bareAcronymDriver{}, feature)

			g := NewWithT(t)
			g.Expect(status).To(Equal(0), output)
		})
	}
}

type bareAcronymDriver struct{}

func (*bareAcronymDriver) ThenHTTPSIsUsedToDownloadAFile() {}

func TestRegisterPreservesParameterlessAcronyms(t *testing.T) {
	t.Parallel()

	tests := map[string]struct{ acronym string }{
		"uppercase": {acronym: "API"},
		"lowercase": {acronym: "api"},
		"mixed":     {acronym: "aPi"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			feature := fmt.Sprintf(`Feature: Literal acronyms
  Scenario: Parameterless methods do not introduce articles
    Then %s is ready
    Then %s2 is ready
`, tc.acronym, tc.acronym)
			status, output := runFeature(t, &parameterlessAcronymDriver{}, feature)

			g := NewWithT(t)
			g.Expect(status).To(Equal(0), output)
		})
	}
}

func TestRegisterRejectsSplitParameterlessAcronym(t *testing.T) {
	t.Parallel()

	status, output := runFeature(t, &parameterlessAcronymDriver{}, `Feature: Literal acronyms
  Scenario: An acronym is not an article followed by a word
    Then a pi is ready
`)

	g := NewWithT(t)
	g.Expect(status).NotTo(Equal(0), output)
}

type parameterlessAcronymDriver struct{}

func (*parameterlessAcronymDriver) ThenAPIIsReady()  {}
func (*parameterlessAcronymDriver) ThenAPI2IsReady() {}

func TestRegisterSupportsDigitSuffixedAcronyms(t *testing.T) {
	t.Parallel()

	tests := map[string]struct{ acronym string }{
		"uppercase": {acronym: "HTTP2"},
		"lowercase": {acronym: "http2"},
		"mixed":     {acronym: "hTtP2"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			feature := fmt.Sprintf(`Feature: Digit-suffixed acronyms
  Scenario: Acronym letters accept any capitalization
    Then %s is ready
`, tc.acronym)
			status, output := runFeature(t, &digitAcronymDriver{}, feature)

			g := NewWithT(t)
			g.Expect(status).To(Equal(0), output)
		})
	}
}

type digitAcronymDriver struct{}

func (*digitAcronymDriver) ThenHTTP2IsReady() {}

func TestRegisterSupportsDigitSuffixedAcronymLabels(t *testing.T) {
	t.Parallel()

	status, output := runFeature(t, &digitAcronymLabelDriver{}, `Feature: Digit-suffixed labels
  Scenario: Leading A still introduces a digit-suffixed acronym label
    Then api2 "value"
`)

	g := NewWithT(t)
	g.Expect(status).To(Equal(0), output)
}

type digitAcronymLabelDriver struct{}

func (*digitAcronymLabelDriver) ThenAAPI2(value string) error {
	if value != "value" {
		return fmt.Errorf("incorrect API2 %q", value)
	}

	return nil
}

func TestRegisterRejectsUnprotectedAmbiguousAcronym(t *testing.T) {
	t.Parallel()

	err := Register(&godog.ScenarioContext{}, &ambiguousAcronymDriver{})

	g := NewWithT(t)
	g.Expect(err).To(MatchError(And(
		ContainSubstring("ThenAPIHasAURL"),
		ContainSubstring("marker count"),
	)))
}

type ambiguousAcronymDriver struct{}

func (*ambiguousAcronymDriver) ThenAPIHasAURL(_ string) error { return nil }

func TestRegisterSplitsCapitalCasedWords(t *testing.T) {
	t.Parallel()

	status, output := runFeature(t, &acronymDriver{}, `Feature: Acronyms
  Scenario: Acronyms use CapitalCase in method names
    Then the http server is ready
`)

	g := NewWithT(t)
	g.Expect(status).To(Equal(0), output)
}

type acronymDriver struct{}

//nolint:revive,staticcheck // BDD step words use CapitalCase, including acronyms.
func (*acronymDriver) ThenTheHttpServerIsReady() {}

func TestRegisterRejectsTextOutsideExpression(t *testing.T) {
	t.Parallel()

	tests := map[string]struct{ step string }{
		"prefix":          {step: `unexpected it fails with error "message"`},
		"suffix":          {step: `it fails with error "message" unexpected`},
		"embedded quotes": {step: `it fails with error "a "quoted" message"`},
		"remaining case":  {step: `it FAILS with error "message"`},
		"unquoted string": {step: `it fails with error message`},
		"missing literal": {step: `it fails with "message"`},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			feature := "Feature: Boundaries\n  Scenario: Whole step must match\n    Then " + tc.step
			status, output := runFeature(t, &errorDriver{want: "message"}, feature)

			g := NewWithT(t)
			g.Expect(status).NotTo(Equal(0))

			g.Expect(output).To(ContainSubstring("undefined"))
		})
	}
}

func TestRegisterCapturesAcronymLabels(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		url  string
		uuid string
	}{
		"uppercase": {url: "URL", uuid: "UUID"},
		"lowercase": {url: "url", uuid: "uuid"},
		"mixed":     {url: "uRl", uuid: "uUiD"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			feature := fmt.Sprintf(`Feature: Acronym parameters
  Scenario: Parameter labels accept any capitalization
    Given %s "https://example.com/CaseSensitive"
    Then it has %s "abc-123"
    Then %s "https://example.com/CaseSensitive" has %s "abc-123"
`, tc.url, tc.uuid, tc.url, tc.uuid)
			status, output := runFeature(t, &acronymParameterDriver{}, feature)

			g := NewWithT(t)
			g.Expect(status).To(Equal(0), output)
		})
	}
}

func TestRegisterCapturesCapitalizedParameterLabel(t *testing.T) {
	t.Parallel()

	status, output := runFeature(t, &errorDriver{want: "MiXeD message"}, `Feature: Parameter labels
  Scenario: Ordinary labels accept uppercase spelling without changing values
    Then it fails with ERROR "MiXeD message"
`)

	g := NewWithT(t)
	g.Expect(status).To(Equal(0), output)
}

type acronymParameterDriver struct{}

func (*acronymParameterDriver) GivenAUrl(value string) error {
	if value != "https://example.com/CaseSensitive" {
		return fmt.Errorf("incorrect URL %q", value)
	}

	return nil
}

func (*acronymParameterDriver) ThenItHasAUuid(value string) error {
	if value != "abc-123" {
		return fmt.Errorf("incorrect UUID %q", value)
	}

	return nil
}

func (*acronymParameterDriver) ThenAUrlHasAUuid(url string, id string) error {
	if url != "https://example.com/CaseSensitive" || id != "abc-123" {
		return fmt.Errorf("incorrect URL %q or UUID %q", url, id)
	}

	return nil
}

func TestRegisterCapturesLabelAfterLiteralAcronym(t *testing.T) {
	t.Parallel()

	status, output := runFeature(t, &literalAPIDriver{}, `Feature: Literal acronyms
	  Scenario: Only the parameter label is fully case insensitive
	    Then the api has URL "https://example.com"
	    Then The Api Has uRl "https://example.com"
	`)

	g := NewWithT(t)
	g.Expect(status).To(Equal(0), output)
}

type literalAPIDriver struct{}

//nolint:revive,staticcheck // BDD step words use CapitalCase, including acronyms.
func (*literalAPIDriver) ThenTheApiHasAUrl(value string) error {
	if value != "https://example.com" {
		return fmt.Errorf("incorrect API URL %q", value)
	}

	return nil
}

func TestRegisterKeepsOrdinaryWordsCaseSensitive(t *testing.T) {
	t.Parallel()

	tests := map[string]struct{ step string }{
		"acronym": {step: `the API has URL "https://example.com"`},
		"verb":    {step: `the api HAS URL "https://example.com"`},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			feature := "Feature: Literal capitalization\n  Scenario: Preserve ordinary words\n    Then " + tc.step
			status, output := runFeature(t, &literalAPIDriver{}, feature)

			g := NewWithT(t)
			g.Expect(status).NotTo(Equal(0))

			g.Expect(output).To(ContainSubstring("undefined"))
		})
	}
}
