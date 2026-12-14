package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testRepoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func readRepoFile(t *testing.T, root, name string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestAgentDocsStaySmallAndNonredundant(t *testing.T) {
	root := testRepoRoot(t)
	agents := readRepoFile(t, root, "AGENTS.md")
	claude := readRepoFile(t, root, "CLAUDE.md")
	if total := len(agents) + len(claude); total > 3000 {
		t.Fatalf("root agent instructions exceed the 3000-byte context budget: %d", total)
	}
	for _, doc := range []struct {
		name string
		body string
	}{{"AGENTS.md", agents}, {"CLAUDE.md", claude}} {
		for _, dead := range []string{"BEGIN BEADS", "_Add your", "openrouter/"} {
			if strings.Contains(doc.body, dead) {
				t.Fatalf("%s contains stale or generated prose marker %q", doc.name, dead)
			}
		}
	}
}

func TestFeedArtifactsMatchPublishWorkflow(t *testing.T) {
	root := testRepoRoot(t)
	workflow := readRepoFile(t, root, ".github/workflows/refresh-profile.yml")
	for _, name := range []string{"LATEST.md", "feed.json", "latest-dark.svg", "latest-light.svg"} {
		if !strings.Contains(workflow, name) {
			t.Fatalf("publish workflow does not publish generated artifact %s", name)
		}
		if _, err := os.Stat(filepath.Join(root, name)); !os.IsNotExist(err) {
			t.Fatalf("generated artifact %s must not exist on main", name)
		}
	}
}

func TestFeedHelperHasNoThirdPartyModules(t *testing.T) {
	root := testRepoRoot(t)
	goMod := readRepoFile(t, root, "go.mod")
	if strings.Contains(goMod, "\nrequire") {
		t.Fatal("profile-feed must remain standard-library only")
	}
}
