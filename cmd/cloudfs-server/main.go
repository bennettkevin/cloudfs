// Command cloudfs-server is the CloudFS API server. Later it also runs the
// background workers and admin commands (ADR-0020).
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
		fmt.Println("cloudfs-server", version.Version)
		return
	}

	fmt.Fprintln(os.Stderr, "cloudfs-server: nothing to do yet; try --version")
	os.Exit(2)
}
