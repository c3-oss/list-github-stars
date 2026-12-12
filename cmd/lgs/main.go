package main

import (
	"context"
	"fmt"
	"os"

	"github.com/c3-oss/list-github-stars/cmd/lgs/cli"
)

func main() {
	if err := cli.New().Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
