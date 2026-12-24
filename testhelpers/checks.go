package testhelpers

import (
	"context"
	"encoding/json"
	"io"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// inspectConfig is the part of `docker image inspect` we look at.
type inspectConfig struct {
	User   string            `json:"User"`
	Labels map[string]string `json:"Labels"`
}

func inspectImage(t *testing.T, image string) inspectConfig {
	t.Helper()

	inspect := func() ([]byte, error) {
		return exec.Command("docker", "image", "inspect", "--format", "{{json .Config}}", image).Output()
	}
	out, err := inspect()
	if err != nil {
		// Not local yet (e.g. a digest pushed by the release build): pull it.
		if pull, perr := exec.Command("docker", "pull", "--quiet", image).CombinedOutput(); perr != nil {
			t.Fatalf("image %q is not available locally and could not be pulled: %v\n%s", image, perr, pull)
		}
		if out, err = inspect(); err != nil {
			t.Fatalf("docker image inspect %q: %v", image, err)
		}
	}

	var cfg inspectConfig
	if err := json.Unmarshal(out, &cfg); err != nil {
		t.Fatalf("parsing image config: %v", err)
	}
	return cfg
}

func checkMetadata(t *testing.T, image string, spec Spec) {
	cfg := inspectImage(t, image)

	// USER is "user[:group]"; only the user part decides whether it is root.
	user, _, _ := strings.Cut(cfg.User, ":")
	switch user {
	case "", "0", "root":
		t.Errorf("image runs as root (USER=%q); it must run as a non-root user", cfg.User)
	}

	for _, label := range spec.RequiredLabels {
		if cfg.Labels[label] == "" {
			t.Errorf("image label %q is missing or empty", label)
		}
	}
}

// checkFilesAndCommands looks inside the image without running the app.
func checkFilesAndCommands(t *testing.T, image string, spec Spec) {
	if len(spec.ExpectedFiles) == 0 && len(spec.Commands) == 0 {
		t.Skip("no ExpectedFiles or Commands configured")
	}

	ctr, err := start(t, idle(image))
	if err != nil {
		t.Fatalf("starting container: %v", err)
	}

	for _, path := range spec.ExpectedFiles {
		t.Run("exists "+path, func(t *testing.T) {
			code, out := execIn(t, ctr, []string{"test", "-e", path})
			if code != 0 {
				t.Errorf("%s does not exist in the image (exit %d)\n%s", path, code, out)
			}
		})
	}

	for _, c := range spec.Commands {
		t.Run("run "+strings.Join(c.Args, " "), func(t *testing.T) {
			code, out := execIn(t, ctr, c.Args)
			if code != c.ExitCode {
				t.Errorf("exit code %d, want %d\n%s", code, c.ExitCode, out)
			}
			if c.OutputContains != "" && !strings.Contains(out, c.OutputContains) {
				t.Errorf("output does not contain %q\n%s", c.OutputContains, out)
			}
		})
	}
}

func execIn(t *testing.T, ctr testcontainers.Container, args []string) (int, string) {
	t.Helper()
	code, r, err := ctr.Exec(context.Background(), args)
	if err != nil {
		t.Fatalf("exec %v: %v", args, err)
	}
	b, _ := io.ReadAll(r)
	return code, string(b)
}

// checkStarts runs the real entrypoint and waits for the health endpoint.
func checkStarts(t *testing.T, image string, spec Spec) {
	port := spec.Port + "/tcp"
	health := wait.ForHTTP(spec.HealthPath).
		WithPort(port).
		WithStatusCodeMatcher(func(status int) bool { return status == spec.HealthStatus }).
		WithStartupTimeout(spec.StartupTimeout)
	if spec.HealthBodyContains != "" {
		health = health.WithResponseMatcher(func(body io.Reader) bool {
			b, _ := io.ReadAll(body)
			return strings.Contains(string(b), spec.HealthBodyContains)
		})
	}

	ctr, err := start(t, testcontainers.ContainerRequest{
		Image:        image,
		Env:          spec.Env,
		ExposedPorts: []string{port},
		Tmpfs:        configTmpfs,
		WaitingFor:   health,
	})
	if err != nil {
		t.Fatalf("%s did not return %d on port %s within %s: %v", spec.HealthPath, spec.HealthStatus, spec.Port, spec.StartupTimeout, err)
	}

	// Let a crash loop or late exit show up before declaring success.
	time.Sleep(3 * time.Second)
	state, err := ctr.State(context.Background())
	if err != nil {
		t.Fatalf("reading container state: %v", err)
	}
	if !state.Running {
		t.Fatalf("container stopped after becoming healthy (status %q, exit code %d)", state.Status, state.ExitCode)
	}

	if len(spec.LogContains) > 0 {
		logs, err := ctr.Logs(context.Background())
		if err != nil {
			t.Fatalf("reading logs: %v", err)
		}
		defer logs.Close()
		b, _ := io.ReadAll(logs)
		for _, want := range spec.LogContains {
			if !strings.Contains(string(b), want) {
				t.Errorf("logs do not contain %q", want)
			}
		}
	}
}
