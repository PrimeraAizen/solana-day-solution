package app

import (
	"fmt"
	"runtime"
)

// Version information - can be set during build time
var (
	// Version is the application version
	Version = "1.0.0-dev"
	
	// GitCommit is the git commit hash
	GitCommit = "unknown"
	
	// BuildTime is when the binary was built
	BuildTime = "unknown"
	
	// GoVersion is the Go version used to build
	GoVersion = runtime.Version()
)

// VersionInfo represents version information
type VersionInfo struct {
	Version   string `json:"version"`
	GitCommit string `json:"gitCommit"`
	BuildTime string `json:"buildTime"`
	GoVersion string `json:"goVersion"`
}

// GetVersion returns version information
func GetVersion() *VersionInfo {
	return &VersionInfo{
		Version:   Version,
		GitCommit: GitCommit,
		BuildTime: BuildTime,
		GoVersion: GoVersion,
	}
}

// PrintVersion prints version information to stdout
func PrintVersion() {
	fmt.Printf("JitoFlow Backend v%s\n", Version)
	fmt.Printf("Git Commit: %s\n", GitCommit)
	fmt.Printf("Build Time: %s\n", BuildTime)
	fmt.Printf("Go Version: %s\n", GoVersion)
	fmt.Println()
}

// GetVersionString returns a formatted version string
func GetVersionString() string {
	return fmt.Sprintf("v%s (%s)", Version, GitCommit)
}
