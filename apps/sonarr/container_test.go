package sonarr_test

import (
	"testing"

	"github.com/IDKHomeLab/containers/testhelpers"
)

func TestImage(t *testing.T) {
	testhelpers.Run(t, testhelpers.Spec{
		Port:       "8989",
		HealthPath: "/ping",
		// Sonarr v4 answers 200 on every path, so check the body too. Only match
		// the value: v4 pretty-prints the JSON ("status": "OK"), v5 does not.
		HealthBodyContains: `"OK"`,
		ExpectedFiles: []string{
			"/app/bin/Sonarr",
			"/app/package_info",
			"/entrypoint.sh",
		},
	})
}
