package testhelpers

import (
	"context"
	"io"
	"testing"

	"github.com/testcontainers/testcontainers-go"
)

// configTmpfs gives the app an empty, writable /config owned by nobody:nogroup,
// like a fresh volume mounted by a user.
var configTmpfs = map[string]string{"/config": "rw,uid=65534,gid=65534,mode=0755"}

// start runs the request and registers cleanup. Container logs are printed
// when the test fails. The container is returned even if it failed to become
// ready, so callers can still inspect it.
func start(t *testing.T, req testcontainers.ContainerRequest) (testcontainers.Container, error) {
	t.Helper()

	ctr, err := testcontainers.GenericContainer(context.Background(), testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	testcontainers.CleanupContainer(t, ctr)
	// Registered after CleanupContainer, so it runs first (cleanups are LIFO)
	// while the container still exists.
	t.Cleanup(func() {
		if t.Failed() {
			dumpLogs(t, ctr)
		}
	})
	return ctr, err
}

func dumpLogs(t *testing.T, ctr testcontainers.Container) {
	if ctr == nil {
		return
	}
	logs, err := ctr.Logs(context.Background())
	if err != nil {
		t.Logf("could not read container logs: %v", err)
		return
	}
	defer logs.Close()
	b, _ := io.ReadAll(logs)
	t.Logf("container logs:\n%s", b)
}

// idle returns a request that keeps the image running without its real
// entrypoint, for checks that only need to look inside it.
func idle(image string) testcontainers.ContainerRequest {
	return testcontainers.ContainerRequest{
		Image: image,
		// sleep as PID 1 ignores SIGTERM, so trap it to stop immediately.
		Entrypoint: []string{"sh", "-c", "trap 'exit 0' TERM; sleep 300 & wait"},
		Tmpfs:      configTmpfs,
	}
}
