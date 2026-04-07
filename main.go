package main

import (
	"autocheck/internal/runner"
	"autocheck/internal/structs"
	"context"
	"flag"
	"fmt"
	"strconv"
	"time"
)

func main() {
	ctx := context.Context(context.Background())

	code := flag.String("code", "", "code to run")
	testNumber := flag.String("task", "", "task number to run")
	flag.Parse()

	test, _ := strconv.Atoi(*testNumber)
	code_inp := structs.RunRequest{Code: *code, Timeout: time.Duration(1) * time.Second, Test: test}

	outp, _ := runner.RunAllTests(ctx, code_inp)
	for _, out := range outp {
		if out.Status == "OK" {
			fmt.Printf("Test %v, Status: %v, Time: %v\n\n", out.TestNum, out.Status, out.Time)
		} else {
			fmt.Printf("Test %v, Status: %v, Time: %v\nError:\n%v\n\n", out.TestNum, out.Status, out.Time, out.Error)
		}
	}
}
