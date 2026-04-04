package structs

import "time"

// RunResult result of test
type RunResult struct {
	Output    string
	Error     string
	Status    string
	Time      time.Duration
	TestNum   int
	InputFile string
}
