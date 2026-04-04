package structs

import "time"

// RunRequest request test
type RunRequest struct {
	Code    string
	Timeout time.Duration
	Test    int
}
