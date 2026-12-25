package prowlarr_test

import (
	"testing"

	"github.com/IDKHomeLab/containers/testhelpers"
)

func TestImage(t *testing.T) {
	testhelpers.Run(t, testhelpers.Spec{
		Port:       "9696",
		HealthPath: "/ping",
		// Prowlarr answers 200 on every path, so check the body too. Only match
		// the value: the JSON is pretty-printed ("status": "OK").
		HealthBodyContains: `"OK"`,
		ExpectedFiles: []string{
			"/app/bin/Prowlarr",
			"/app/package_info",
			"/entrypoint.sh",
		},
	})
}
