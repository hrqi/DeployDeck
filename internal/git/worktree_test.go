package git_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/malavolta/DeployDeck/internal/exec"
	"github.com/malavolta/DeployDeck/internal/git"
)

func TestChangedFilesFilter_ACMR(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test skipped in short mode")
	}
	repo := initTestRepo(t)
	writeFile(t, repo, "keep.txt", "v1\n")
	writeFile(t, repo, "modify.txt", "v1\n")
	writeFile(t, repo, "delete.txt", "v1\n")
	gitRun(t, repo, "add", ".")
	gitRun(t, repo, "commit", "-m", "base")
	gitRun(t, repo, "branch", "target")

	gitRun(t, repo, "checkout", "-b", "feature")
	writeFile(t, repo, "modify.txt", "v2\n")
	writeFile(t, repo, "added.txt", "new\n")
	if err := os.Remove(filepath.Join(repo, "delete.txt")); err != nil {
		t.Fatal(err)
	}
	gitRun(t, repo, "add", "-A")
	gitRun(t, repo, "commit", "-m", "changes")

	svc := git.New(exec.NewOSRunner())
	got, err := svc.ChangedFilesFilter(context.Background(), repo, "target", "HEAD", "ACMR")
	if err != nil {
		t.Fatalf("ChangedFilesFilter: %v", err)
	}
	want := []string{"added.txt", "modify.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ChangedFilesFilter = %v, want %v", got, want)
	}
}

func TestAddDetachedWorktree_DoesNotTouchWorkingTree(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test skipped in short mode")
	}
	repo := initTestRepo(t)
	writeFile(t, repo, "a.cls", "base\n")
	gitRun(t, repo, "add", ".")
	gitRun(t, repo, "commit", "-m", "base")
	gitRun(t, repo, "branch", "target")

	gitRun(t, repo, "checkout", "-b", "feature")
	writeFile(t, repo, "a.cls", "feature\n")
	gitRun(t, repo, "add", ".")
	gitRun(t, repo, "commit", "-m", "update")

	svc := git.New(exec.NewOSRunner())
	wtPath, cleanup, err := svc.AddDetachedWorktree(context.Background(), repo, "target")
	if err != nil {
		t.Fatalf("AddDetachedWorktree: %v", err)
	}

	destBytes, err := os.ReadFile(filepath.Join(wtPath, "a.cls"))
	if err != nil {
		_ = cleanup()
		t.Fatalf("reading worktree file: %v", err)
	}
	if string(destBytes) != "base\n" {
		_ = cleanup()
		t.Fatalf("worktree a.cls = %q, want %q", destBytes, "base\n")
	}

	srcBytes, err := os.ReadFile(filepath.Join(repo, "a.cls"))
	if err != nil {
		_ = cleanup()
		t.Fatalf("reading working tree file: %v", err)
	}
	if string(srcBytes) != "feature\n" {
		_ = cleanup()
		t.Fatalf("working tree a.cls = %q, want %q", srcBytes, "feature\n")
	}

	if err := cleanup(); err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	if _, err := os.Stat(wtPath); !os.IsNotExist(err) {
		t.Fatalf("expected worktree %s to be removed, stat err = %v", wtPath, err)
	}
}
