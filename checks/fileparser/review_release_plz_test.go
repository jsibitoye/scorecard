package fileparser

import (
	"fmt"
	"testing"

	"github.com/ossf/scorecard/v5/internal/ghworkflow"
)

// TestReviewReleasePlzDryRun checks release-plz-only workflows, with no other
// publishing steps that could legitimately make the workflow match.
func TestReviewReleasePlzDryRun(t *testing.T) {
	tests := []struct {
		name string
		step string
		want bool
	}{
		{"action_default", "uses: release-plz/action@v0.5", true},
		{"action_release", "uses: release-plz/action@v0.5\n        with:\n          command: release", true},
		{"action_release_pr", "uses: release-plz/action@v0.5\n        with:\n          command: release-pr", false},
		{"action_dry_true", "uses: release-plz/action@v0.5\n        with:\n          command: release\n          dry_run: \"true\"", false},
		{"action_dry_false", "uses: release-plz/action@v0.5\n        with:\n          command: release\n          dry_run: \"false\"", false},
		{"action_dry_one", "uses: release-plz/action@v0.5\n        with:\n          command: release\n          dry_run: \"1\"", false},
		{"action_dry_empty", "uses: release-plz/action@v0.5\n        with:\n          command: release\n          dry_run: \"\"", true},
		{"legacy_dry_false", "uses: MarcoIeni/release-plz-action@v0.5\n        with:\n          command: release\n          dry_run: \"false\"", false},
		{"cli_release", "run: release-plz release", true},
		{"cli_release_pr", "run: release-plz release-pr", false},
		{"cli_dry_run", "run: release-plz release --dry-run", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := fmt.Sprintf("name: release-plz review\non: push\njobs:\n  release:\n    runs-on: ubuntu-latest\n    steps:\n      - %s\n", tt.step)
			workflow, errs := ghworkflow.Parse([]byte(content))
			if len(errs) != 0 || workflow == nil {
				t.Fatalf("cannot parse workflow: %v", errs)
			}
			_, got := IsPackagingWorkflow(workflow, ".github/workflows/release.yml")
			t.Logf("packaging=%v want=%v", got, tt.want)
			if got != tt.want {
				t.Errorf("IsPackagingWorkflow()=%v, want %v", got, tt.want)
			}
		})
	}
}
