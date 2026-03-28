package output

import (
	"encoding/xml"
	"fmt"
	"io"

	"github.com/JSLEEKR/mcptest/internal/runner"
)

// JUnitFormatter outputs test results in JUnit XML format for CI integration.
type JUnitFormatter struct{}

type junitTestSuites struct {
	XMLName xml.Name         `xml:"testsuites"`
	Name    string           `xml:"name,attr"`
	Tests   int              `xml:"tests,attr"`
	Failures int             `xml:"failures,attr"`
	Errors  int              `xml:"errors,attr"`
	Skipped int              `xml:"skipped,attr"`
	Time    float64          `xml:"time,attr"`
	Suites  []junitTestSuite `xml:"testsuite"`
}

type junitTestSuite struct {
	Name     string          `xml:"name,attr"`
	Tests    int             `xml:"tests,attr"`
	Failures int             `xml:"failures,attr"`
	Errors   int             `xml:"errors,attr"`
	Skipped  int             `xml:"skipped,attr"`
	Time     float64         `xml:"time,attr"`
	Cases    []junitTestCase `xml:"testcase"`
}

type junitTestCase struct {
	Name      string        `xml:"name,attr"`
	Classname string        `xml:"classname,attr"`
	Time      float64       `xml:"time,attr"`
	Failure   *junitFailure `xml:"failure,omitempty"`
	Error     *junitError   `xml:"error,omitempty"`
	Skipped   *junitSkipped `xml:"skipped,omitempty"`
}

type junitFailure struct {
	Message string `xml:"message,attr"`
	Type    string `xml:"type,attr"`
	Body    string `xml:",chardata"`
}

type junitError struct {
	Message string `xml:"message,attr"`
	Type    string `xml:"type,attr"`
	Body    string `xml:",chardata"`
}

type junitSkipped struct {
	Message string `xml:"message,attr,omitempty"`
}

// Format writes the test results in JUnit XML format.
func (f *JUnitFormatter) Format(w io.Writer, result *runner.RunResult) error {
	p, fl, sk, e := result.Counts()

	suites := junitTestSuites{
		Name:     "mcptest",
		Tests:    p + fl + sk + e,
		Failures: fl,
		Errors:   e,
		Skipped:  sk,
		Time:     result.Duration.Seconds(),
	}

	for _, suite := range result.Suites {
		sp, sf, ss, se := suite.Counts()
		js := junitTestSuite{
			Name:     suite.Name,
			Tests:    sp + sf + ss + se,
			Failures: sf,
			Errors:   se,
			Skipped:  ss,
			Time:     suite.Duration.Seconds(),
		}

		for _, t := range suite.Results {
			tc := junitTestCase{
				Name:      t.Name,
				Classname: fmt.Sprintf("mcptest.%s", suite.Name),
				Time:      t.Duration.Seconds(),
			}

			switch t.Status {
			case runner.StatusFail:
				body := t.Message
				for _, d := range t.Details {
					body += "\n" + d
				}
				tc.Failure = &junitFailure{
					Message: t.Message,
					Type:    "AssertionError",
					Body:    body,
				}
			case runner.StatusError:
				tc.Error = &junitError{
					Message: t.Message,
					Type:    "Error",
					Body:    t.Message,
				}
			case runner.StatusSkip:
				tc.Skipped = &junitSkipped{
					Message: t.Message,
				}
			}

			js.Cases = append(js.Cases, tc)
		}

		suites.Suites = append(suites.Suites, js)
	}

	fmt.Fprintf(w, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	encoder := xml.NewEncoder(w)
	encoder.Indent("", "  ")
	return encoder.Encode(suites)
}
