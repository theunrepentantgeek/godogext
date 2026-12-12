# godog-ext

I'm finding the [godog](https://github.com/cucumber/godog) BDD library extremely useful for specifying desired behaviour of code, particularly when I'm having an agent do the implementation.

But, I'm finding some aspects of godog repetitive, so this package is an attempt at removing some of the boilerplate, allowing me to get to executable specifications even faster.

## Step registration

`godogext.Register` turns a driver struct's exported `Given`, `When`, and `Then` methods
into Godog steps. Method names provide the text; parameter types determine which
values to capture. You don't need handwritten regular expressions.

### Registering a driver

Pass a non-nil pointer to a driver struct to `Register` from your suite's
`ScenarioInitializer`:

```go
package steps

import (
    "fmt"

    "github.com/cucumber/godog"
    godogext "github.com/theunrepentantgeek/godog-ext"
)

type counterDriver struct {
    value int
}

func (d *counterDriver) GivenAnEmptyCounter() {
    d.value = 0
}

func (d *counterDriver) WhenIAddAnAmount(amount int) {
    d.value += amount
}

func (d *counterDriver) ThenTheCounterHasAValue(value int) error {
    if d.value != value {
        return fmt.Errorf("unexpected counter value: %d", d.value)
    }

    return nil
}

func InitializeScenario(ctx *godog.ScenarioContext) {
    driver := &counterDriver{}
    if err := godogext.Register(ctx, driver); err != nil {
        panic(err)
    }
}
```

Set `ScenarioInitializer: InitializeScenario` on your `godog.TestSuite`. The
methods above match this feature:

```gherkin
Feature: Counter
  Scenario: Adding an amount
    Given an empty counter
    When I add amount 3
    Then the counter has value 3
```

### How method names become steps

- Exported methods beginning with the word `Given`, `When`, or `Then` become
  steps for that keyword. Other methods are ignored; `GivenishHelper` is not a
  step. Godog's `And` and `But` inherit the preceding step's keyword.
- The prefix is removed and the remaining name is split into words.
  `GivenAnEmptyCounter` becomes `an empty counter`. Without parameters, articles
  such as `A` and `An` remain literal words.
- With parameters, each `A` or `An` introduces a one-word label and a captured
  value. `WhenIAddAnAmount(amount int)` becomes `I add amount 3`: the article is
  omitted from the feature text.
- Captures follow parameter order. For example,
  `ThenANameHasACount(name string, count int)` matches
  `Then name "Alice" has count 3`. Every parameter needs one marker; in methods
  with parameters, every article is treated as a marker.

Matching covers the whole step text, with a single space between words. Ordinary
words accept either case for their first letter, but the remaining letters must
match: `empty` and `Empty` match `Empty`; `EMPTY` does not. Parameter labels are
fully case-insensitive.

#### Acronyms

All-caps acronyms are kept together and match any capitalization.
`ThenAPIIsReady()` matches `Then API is ready` or `Then api is ready`, including
mixed case. Digit suffixes stay attached: `ThenHTTP2IsReady()` matches
`Then http2 is ready`.

In methods with parameters, an unprotected acronym beginning with `A` is
interpreted as an article followed by a label. Use `The` before a literal acronym:
`ThenTheAPIHasAURL(url string)` matches
`Then the API has URL "https://example.com"`. Alternatively, use CapitalCase
spellings such as `ThenTheApiHasAUrl`; literal `Api` then matches `api` or `Api`,
not `API`.

### Parameter types

The parameter's Go type determines the accepted value:

| Go type | Example feature text after the label |
| --- | --- |
| `string` | `"Alice"` |
| `int` | `3`, `-12`, `+12` |
| `float32`, `float64` | `1.5`, `.5`, `-1.25e3` |
| `bool` | `true`, `FALSE` (any capitalization) |
| `time.Duration` | `"250ms"`, `"1h30m"` |
| `time.Time` | `"2026-12-04T08:21:12Z"` (RFC 3339, optional fractional seconds) |

Strings, durations, and timestamps must be double-quoted. Strings may be empty
but cannot contain double quotes. Only the listed types are supported.

### Validation and errors

Methods may return nothing or a single `error`; variadic methods are unsupported.
A returned error fails the step. Invalid captured values fail without invoking
the method.

`Register` validates all discovered methods before registering any of them. It
returns an error for invalid signatures, mismatched markers, duplicate
expressions within the same keyword, or a driver with no step methods. The same
expression may be used under different keywords.
