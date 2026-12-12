package godogext

import (
	"errors"
	"fmt"
	"testing"
	"time"

	. "github.com/onsi/gomega"
)

func TestRegisterCapturesAnError(t *testing.T) {
	t.Parallel()

	tests := map[string]struct{ value string }{
		"message": {value: "something went wrong"},
		"empty":   {value: ""},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			driver := &errorDriver{want: tc.value}
			status, output := runFeature(t, driver, fmt.Sprintf(`Feature: Article parameters
  Scenario: Capture a named error
    Then it fails with error "%s"
`, tc.value))

			g := NewWithT(t)
			g.Expect(status).To(Equal(0), output)
		})
	}
}

type errorDriver struct{ want string }

func (d *errorDriver) ThenItFailsWithAnError(value string) error {
	if value != d.want {
		return fmt.Errorf("got error %q, want %q", value, d.want)
	}

	return nil
}

func TestRegisterCapturesMultipleParameters(t *testing.T) {
	t.Parallel()

	status, output := runFeature(t, &reportDriver{}, `Feature: Multiple parameters
  Scenario: Values follow article order
    Then the report selects test "TestAlpha" from package "example.com/alpha"
`)

	g := NewWithT(t)
	g.Expect(status).To(Equal(0), output)
}

type reportDriver struct{}

func (*reportDriver) ThenTheReportSelectsATestFromAPackage(test string, pkg string) error {
	if test != "TestAlpha" || pkg != "example.com/alpha" {
		return fmt.Errorf("incorrect report values: test %q, package %q", test, pkg)
	}

	return nil
}

func TestRegisterCapturesNumericValues(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		driver any
		value  string
	}{
		"negative integer":  {driver: &intDriver{want: -12}, value: "-12"},
		"positive integer":  {driver: &intDriver{want: 12}, value: "+12"},
		"zero integer":      {driver: &intDriver{want: 0}, value: "0"},
		"float32":           {driver: &float32Driver{want: 1.5}, value: "1.5"},
		"float64 exponent":  {driver: &float64Driver{want: -1.25e3}, value: "-1.25e3"},
		"leading fraction":  {driver: &float64Driver{want: 0.5}, value: ".5"},
		"trailing decimal":  {driver: &float64Driver{want: 1}, value: "1."},
		"positive exponent": {driver: &float64Driver{want: 150}, value: "+1.5E+2"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			feature := "Feature: Numbers\n  Scenario: Capture number\n    Then it has value " + tc.value
			status, output := runFeature(t, tc.driver, feature)

			g := NewWithT(t)
			g.Expect(status).To(Equal(0), output)
		})
	}
}

type intDriver struct{ want int }

func (d *intDriver) ThenItHasAValue(value int) error {
	if value != d.want {
		return fmt.Errorf("got %d, want %d", value, d.want)
	}

	return nil
}

type float32Driver struct{ want float32 }

func (d *float32Driver) ThenItHasAValue(value float32) error {
	if value != d.want {
		return fmt.Errorf("got %g, want %g", value, d.want)
	}

	return nil
}

type float64Driver struct{ want float64 }

func (d *float64Driver) ThenItHasAValue(value float64) error {
	if value != d.want {
		return fmt.Errorf("got %g, want %g", value, d.want)
	}

	return nil
}

func TestRegisterBool(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		text  string
		value bool
	}{
		"true":        {text: "true", value: true},
		"false":       {text: "false", value: false},
		"title true":  {text: "True", value: true},
		"upper false": {text: "FALSE", value: false},
		"mixed true":  {text: "tRuE", value: true},
		"mixed false": {text: "fAlSe", value: false},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			feature := "Feature: Bool\n  Scenario: Capture flag\n    Then it has flag " + tc.text
			driver := &boolDriver{}
			status, output := runFeature(t, driver, feature)
			g := NewWithT(t)
			g.Expect(status).To(Equal(0), output)

			g.Expect(driver.value).To(Equal(tc.value))
		})
	}
}

type boolDriver struct{ value bool }

func (d *boolDriver) ThenItHasAFlag(value bool) {
	d.value = value
}

func TestRegisterDuration(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		text string
		want time.Duration
	}{
		"milliseconds": {text: "250ms", want: 250 * time.Millisecond},
		"compound":     {text: "1h30m", want: 90 * time.Minute},
		"negative":     {text: "-1.5s", want: -1500 * time.Millisecond},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			driver := &durationDriver{}
			feature := fmt.Sprintf("Feature: Duration\n  Scenario: Capture duration\n"+
				"    Then it has duration %q", tc.text)
			status, output := runFeature(t, driver, feature)
			g := NewWithT(t)
			g.Expect(status).To(Equal(0), output)

			g.Expect(driver.value).To(Equal(tc.want))
		})
	}
}

type durationDriver struct {
	called bool
	value  time.Duration
}

func (d *durationDriver) ThenItHasADuration(value time.Duration) {
	d.called = true
	d.value = value
}

func TestRegisterTimestamp(t *testing.T) {
	t.Parallel()

	tests := map[string]struct{ text string }{
		"offset":     {text: "2026-12-04T21:21:12+13:00"},
		"fractional": {text: "2026-12-04T21:21:12.123456789+13:00"},
		"UTC":        {text: "2026-12-04T08:21:12Z"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			feature := fmt.Sprintf("Feature: Timestamp\n  Scenario: Capture timestamp\n"+
				"    Then it has timestamp %q", tc.text)
			status, output := runFeature(t, &timestampDriver{want: tc.text}, feature)

			g := NewWithT(t)
			g.Expect(status).To(Equal(0), output)
		})
	}
}

type timestampDriver struct{ want string }

func (d *timestampDriver) ThenItHasATimestamp(value time.Time) error {
	got := value.Format(time.RFC3339Nano)
	if got != d.want {
		return fmt.Errorf("got timestamp %q, want %q", got, d.want)
	}

	return nil
}

func TestRegisterMixed(t *testing.T) {
	t.Parallel()

	status, output := runFeature(t, &mixedDriver{}, `Feature: Mixed values
  Scenario: Native and adapted values stay aligned
    Then it has name "alpha" and count 12 and delay "250ms" and timestamp "2026-12-04T21:21:12+13:00"
`)

	g := NewWithT(t)
	g.Expect(status).To(Equal(0), output)
}

type mixedDriver struct{ called bool }

func (d *mixedDriver) ThenItHasANameAndACountAndADelayAndATimestamp(
	name string,
	count int,
	delay time.Duration,
	timestamp time.Time,
) error {
	d.called = true

	if name != "alpha" || count != 12 || delay != 250*time.Millisecond ||
		timestamp.Format(time.RFC3339) != "2026-12-04T21:21:12+13:00" {
		return fmt.Errorf("incorrect mixed values: %q, %d, %s, %s", name, count, delay, timestamp)
	}

	return nil
}

func TestRegisterDurationConversionFailure(t *testing.T) {
	t.Parallel()

	status, output := runFeature(t, &durationDriver{}, `Feature: Invalid duration
  Scenario: Invalid duration fails visibly
    Then it has duration "tomorrow"
`)

	g := NewWithT(t)
	g.Expect(status).NotTo(Equal(0))

	g.Expect(output).To(And(
		ContainSubstring("ThenItHasADuration"),
		ContainSubstring("parameter 1"),
		ContainSubstring("time.Duration"),
	))
}

func TestRegisterDoesNotInvokeDriverAfterConversionFailure(t *testing.T) {
	t.Parallel()

	driver := &durationDriver{}
	status, _ := runFeature(t, driver, `Feature: Invalid duration
  Scenario: Invalid duration does not invoke driver
    Then it has duration "tomorrow"
`)
	g := NewWithT(t)
	g.Expect(status).NotTo(Equal(0))

	g.Expect(driver.called).To(BeFalse())
}

func TestRegisterTimestampConversionFailure(t *testing.T) {
	t.Parallel()

	status, output := runFeature(t, &timestampDriver{}, `Feature: Invalid timestamp
  Scenario: Invalid timestamp fails visibly
    Then it has timestamp "not-a-time"
`)

	g := NewWithT(t)
	g.Expect(status).NotTo(Equal(0))

	g.Expect(output).To(And(
		ContainSubstring("ThenItHasATimestamp"),
		ContainSubstring("parameter 1"),
		ContainSubstring("time.Time"),
	))
}

func TestRegisterPropagatesAdaptedDriverErrors(t *testing.T) {
	t.Parallel()

	status, output := runFeature(t, &adaptedFailureDriver{}, `Feature: Adapted failure
  Scenario: Driver error survives conversion
    Then it has flag true
`)

	g := NewWithT(t)
	g.Expect(status).NotTo(Equal(0))

	g.Expect(output).To(ContainSubstring("adapted driver sentinel"))
}

type adaptedFailureDriver struct{}

func (*adaptedFailureDriver) ThenItHasAFlag(_ bool) error {
	return errors.New("adapted driver sentinel")
}

func TestRegisterDoesNotInvokeDriverAfterTimestampFailure(t *testing.T) {
	t.Parallel()

	driver := &mixedDriver{}
	status, output := runFeature(t, driver, `Feature: Invalid mixed values
  Scenario: A later failed conversion prevents invocation
    Then it has name "alpha" and count 12 and delay "250ms" and timestamp "not-a-time"
`)
	g := NewWithT(t)
	g.Expect(status).NotTo(Equal(0))
	g.Expect(output).To(And(ContainSubstring("parameter 4"), ContainSubstring("time.Time")))

	g.Expect(driver.called).To(BeFalse())
}

func TestRegisterDoesNotInvokeDriverAfterNumericFailure(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		value      string
		diagnostic string
	}{
		"overflow":  {value: "99999999999999999999999999999", diagnostic: "cannot convert argument"},
		"malformed": {value: "twelve", diagnostic: "undefined"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			driver := &integerSink{}
			feature := "Feature: Invalid number\n  Scenario: Reject invalid value\n    Then it has value " + tc.value
			status, output := runFeature(t, driver, feature)
			g := NewWithT(t)
			g.Expect(status).NotTo(Equal(0))
			g.Expect(output).To(ContainSubstring(tc.diagnostic))

			g.Expect(driver.called).To(BeFalse())
		})
	}
}

type integerSink struct{ called bool }

func (d *integerSink) ThenItHasAValue(_ int) { d.called = true }

func TestRegisterKeepsDriverInstancesIndependent(t *testing.T) {
	t.Parallel()

	first := &durationDriver{}
	second := &durationDriver{}
	firstStatus, firstOutput := runFeature(t, first, `Feature: First driver
  Scenario: Set first duration
    Then it has duration "250ms"
`)
	secondStatus, secondOutput := runFeature(t, second, `Feature: Second driver
  Scenario: Set second duration
    Then it has duration "1h30m"
`)
	g := NewWithT(t)
	g.Expect(firstStatus).To(Equal(0), firstOutput)
	g.Expect(secondStatus).To(Equal(0), secondOutput)

	g.Expect([]time.Duration{first.value, second.value}).To(Equal(
		[]time.Duration{250 * time.Millisecond, 90 * time.Minute},
	))
}
