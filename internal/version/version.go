// Package version holds the build version shared by both binaries.
package version

// Version is set at build time by the Makefile:
//
//	go build -ldflags "-X github.com/bennettkevin/cloudfs/internal/version.Version=v0.1.0"
//
// A plain `go build` or `go run` leaves it as "dev".
var Version = "dev"
