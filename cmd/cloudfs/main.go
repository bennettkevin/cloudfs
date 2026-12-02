// Command cloudfs is the CloudFS client: the sync daemon and its CLI.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/bennettkevin/cloudfs/internal/version"
)

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("cloudfs", version.Version)
		return
	}

	fmt.Fprintln(os.Stderr, "cloudfs: nothing to do yet; try --version")
	os.Exit(2)
}
