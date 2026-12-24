package radarr_test

import (
	"testing"

	"github.com/IDKHomeLab/containers/testhelpers"
)

func TestImage(t *testing.T) {
	testhelpers.Run(t, testhelpers.Spec{
		Port:       "7878",
		HealthPath: "/ping",
		// Radarr answers 200 on every path, so check the body too.
		HealthBodyContains: `"status":"OK"`,
		ExpectedFiles: []string{
			"/app/bin/Radarr",
			"/app/package_info",
			"/entrypoint.sh",
		},
	})
}
