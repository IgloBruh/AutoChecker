package main

import (
	"autocheck/internal/runner"
	"context"
	"flag"
	"fmt"
	"strconv"
	"time"
)

func main() {
	ctx := context.Context(context.Background())
	code := flag.String("code", "", "код для запуска")
	testNumber := flag.String("test", "", "номер теста для запуска")
	test, _ := strconv.Atoi(*testNumber)
	flag.Parse()
	code_inp := runner.RunRequest{Code: *code, Timeout: time.Duration(1) * time.Second, Test: test}
	outp, _ := runner.RunAllTests(ctx, code_inp)
	fmt.Println(outp)

}
