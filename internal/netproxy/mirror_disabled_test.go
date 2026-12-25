package netproxy

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	MirrorDisabled = false
	os.Exit(m.Run())
}

func TestMirrorDisabledKeepsURLDirect(t *testing.T) {
	MirrorDisabled = true
	defer func() { MirrorDisabled = false }()
	raw := "https://github.com/reims-go/reims-vgpu/releases/download/runtime-abc1234/SHA256SUMS.txt"
	if got := RewriteGitHubURLWith(GitHubMirrorConfig{Enabled: true, URL: DefaultGitHubMirrorURL}, raw); got != raw {
		t.Fatalf("rewrite = %q, want direct %q", got, raw)
	}
}
