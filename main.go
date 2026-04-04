package main

import (
	"autocheck/internal/runner"
	"context"
	"fmt"
	"time"
)

func main() {
	code_inp := runner.RunRequest{Code: "print(f'loh: {input()}')", Input: "sosal", Timeout: time.Duration(60) * time.Second}
	ctx := context.Context(context.Background())
	outp, _ := runner.Run(ctx, code_inp)
	fmt.Println(outp)

}
