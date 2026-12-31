package health

import (
	"testing"

	"github.com/cli/cli/v2/internal/ghrepo"
	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/cli/cli/v2/pkg/iostreams"
)

func TestHealthFlags(t *testing.T) {
	ios, _, _, _ := iostreams.Test()
	var got *HealthOptions
	cmd := NewCmdHealth(&cmdutil.Factory{IOStreams: ios}, func(opts *HealthOptions) error {
		got = opts
		return nil
	})
	cmd.SetArgs([]string{"owner/project", "--score-only"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if got == nil || got.RepoArg != "owner/project" || !got.ScoreOnly || got.JSONOutput {
		t.Fatalf("unexpected options: %+v", got)
	}
}

func TestHealthGrades(t *testing.T) {
	repo := ghrepo.New("owner", "project")
	for score, grade := range map[int]string{100: "A", 90: "A", 89: "B", 80: "B", 70: "C", 60: "D", 59: "F", 0: "F"} {
		got := calculateHealthReport(repo, []CheckResult{{Score: score, MaxScore: 100}})
		if got.OverallScore != score || got.Grade != grade {
			t.Errorf("score %d: got %d/%s, want %s", score, got.OverallScore, got.Grade, grade)
		}
	}
	if got := calculateHealthReport(repo, nil); got.OverallScore != 0 {
		t.Errorf("empty report scored %d", got.OverallScore)
	}
}
