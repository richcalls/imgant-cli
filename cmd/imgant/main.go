// Command imgant is the ImgAnt command line client.
package main

import (
	"fmt"
	"os"

	"github.com/richcalls/imgant-cli/internal/cli"
)

func main() {
	if err := cli.NewRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
