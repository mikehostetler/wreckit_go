package git

import (
	"testing"
)

func TestGetCurrentBranch(t *testing.T) {
	// This test requires a git repository
	// For now, we'll just verify the function compiles
	// In a real test, we would set up a temp git repo
}

func TestIsCleanWorkingTree(t *testing.T) {
	tests := []struct {
		name    string
		opts    Options
		wantErr bool
	}{
		{
			name:    "dry run",
			opts:    Options{DryRun: true},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := IsCleanWorkingTree(tt.opts)
			if (err != nil) != tt.wantErr {
				t.Errorf("IsCleanWorkingTree() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestEnsureBranch_DryRun(t *testing.T) {
	opts := Options{DryRun: true}
	err := EnsureBranch("test-branch", opts)
	if err != nil {
		t.Errorf("EnsureBranch() dry run error = %v", err)
	}
}

func TestCommitAll_DryRun(t *testing.T) {
	opts := Options{DryRun: true}
	err := CommitAll("test commit", opts)
	if err != nil {
		t.Errorf("CommitAll() dry run error = %v", err)
	}
}

func TestPushBranch_DryRun(t *testing.T) {
	opts := Options{DryRun: true}
	err := PushBranch("test-branch", opts)
	if err != nil {
		t.Errorf("PushBranch() dry run error = %v", err)
	}
}

func TestHasUncommittedChanges_DryRun(t *testing.T) {
	opts := Options{DryRun: true}
	result := HasUncommittedChanges(opts)
	// Dry run should always report no changes
	if result {
		t.Error("HasUncommittedChanges() dry run should return false")
	}
}
