package analyzeResult

import (
	"autocheck/internal/structs"
	"bytes"
	"context"
	"fmt"
	"strings"
)

const (
	StatusSuccess = "OK"
	StatusTLE     = "TLE"
	StatusWA      = "WA"
	StatusRE      = "RE"
)

func AnalyzeResult(ctx context.Context, runErr error, stdout, stderr *bytes.Buffer, testCase structs.TestCase) (string, string, string) {
	// Analyzing output
	var status string
	var errMsg string
	output := stdout.String()

	if ctx.Err() == context.DeadlineExceeded {
		status = StatusTLE
	} else if runErr != nil {
		status = StatusRE
		errMsg = stderr.String()
	} else {
		// Cheking WA only if we have output file
		if testCase.Output != "" {
			// Comparing output
			expected := strings.TrimRight(testCase.Output, "\n\r\t ")
			actual := strings.TrimRight(output, "\n\r\t ")

			if expected == actual {
				status = StatusSuccess
			} else {
				status = StatusWA
				errMsg = fmt.Sprintf("Expected: %s\nGot: %s\n", expected, actual)
			}
		} else {
			// If output file doesn't exist - OK status
			status = StatusSuccess
		}
	}

	return output, status, errMsg
}
