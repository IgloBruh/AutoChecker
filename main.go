package main

import (
	"autocheck/internal/runner"
	"context"
	"flag"
	"fmt"
	"time"
)

func main() {
	code := flag.String("code", "", "код для запуска")
	flag.Parse()
	code_inp := runner.RunRequest{Code: *code, Input: "sosal", Timeout: time.Duration(60) * time.Second}
	ctx := context.Context(context.Background())
	outp, _ := runner.Run(ctx, code_inp)
	fmt.Println(outp)

}
