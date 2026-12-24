// Package testhelpers holds the container smoke tests shared by every app.
//
// An app only describes itself with a Spec in apps/<app>/container_test.go and
// calls Run. The image under test is taken from the TEST_IMAGE environment
// variable, so the same test covers every channel and platform.
package testhelpers

import (
	"os"
	"testing"
	"time"
)

// ImageEnv is the environment variable holding the image reference to test.
const ImageEnv = "TEST_IMAGE"

// Command is run inside the container and its result asserted.
type Command struct {
	// Args is the command and its arguments.
	Args []string
	// ExitCode is the expected exit code (default 0).
	ExitCode int
	// OutputContains, when set, must be a substring of the combined output.
	OutputContains string
}

// Spec is the app specific part of the tests.
type Spec struct {
	// Port is the container TCP port the app serves HTTP on, e.g. "7878".
	Port string
	// HealthPath is requested until it answers HealthStatus, e.g. "/ping".
	HealthPath string
	// HealthStatus is the expected HTTP status of HealthPath (default 200).
	HealthStatus int
	// HealthBodyContains, when set, must be a substring of the HealthPath
	// response body. Use it for apps that answer 200 on every path (single
	// page apps), where the status alone proves nothing.
	HealthBodyContains string
	// StartupTimeout is how long the app gets to become healthy (default 2m).
	StartupTimeout time.Duration

	// ExpectedFiles must exist in the image.
	ExpectedFiles []string
	// Commands are run in the image (with the entrypoint replaced) and asserted.
	Commands []Command
	// LogContains are substrings that must appear in the logs once healthy.
	LogContains []string
	// Env is passed to the container when it is started.
	Env map[string]string
	// RequiredLabels are the image labels that must be set (default: the
	// org.opencontainers.image title, version, source and vendor labels).
	RequiredLabels []string
}

func (s Spec) withDefaults() Spec {
	if s.HealthStatus == 0 {
		s.HealthStatus = 200
	}
	if s.StartupTimeout == 0 {
		s.StartupTimeout = 2 * time.Minute
	}
	if s.RequiredLabels == nil {
		s.RequiredLabels = []string{
			"org.opencontainers.image.title",
			"org.opencontainers.image.version",
			"org.opencontainers.image.source",
			"org.opencontainers.image.vendor",
		}
	}
	return s
}

// Run executes every shared check against the image in TEST_IMAGE.
func Run(t *testing.T, spec Spec) {
	t.Helper()

	image := os.Getenv(ImageEnv)
	if image == "" {
		// Fail rather than skip so CI can never pass by testing nothing.
		t.Fatalf("%s is not set; set it to the image to test, e.g. %s=radarr:master", ImageEnv, ImageEnv)
	}
	if spec.Port == "" || spec.HealthPath == "" {
		t.Fatal("Spec.Port and Spec.HealthPath are required")
	}
	spec = spec.withDefaults()

	t.Run("metadata", func(t *testing.T) { checkMetadata(t, image, spec) })
	t.Run("files", func(t *testing.T) { checkFilesAndCommands(t, image, spec) })
	t.Run("starts", func(t *testing.T) { checkStarts(t, image, spec) })
}
