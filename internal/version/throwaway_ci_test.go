package version

import (
	"os"
	"testing"
)

// Throwaway: checks that the Unit Test Report workflow still builds its report
// when a test fails. It fails only on GitHub Actions. Revert it right after.
func TestThrowawayCIFailure(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		t.Fatal("deliberate failure to check the unit test report workflow")
	}
}
