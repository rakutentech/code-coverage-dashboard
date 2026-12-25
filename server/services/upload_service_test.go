package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func init() {
	Setup()
}
func TestArchiveDirs(t *testing.T) {
	tests := []struct {
		name       string
		assetsDir  string
		orgName    string
		repoName   string
		branchName string
		errWant    error
	}{
		{
			name:       "Remove, make, then remove archive dir",
			assetsDir:  "../assets_testing/",
			orgName:    "test",
			repoName:   "test",
			branchName: "test",
			errWant:    nil,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := NewUploadService()
			err := s.RemoveArchiveDirs(test.assetsDir, test.orgName, test.repoName, test.branchName)
			assert.Equal(t, test.errWant, err)

			dstDir, err := s.MakeArchiveDirs(test.assetsDir, test.orgName, test.repoName, test.branchName)
			assert.Equal(t, test.errWant, err)
			assert.Equal(t, "../assets_testing/test/test/test", dstDir)

			err = s.RemoveArchiveDirs(test.assetsDir, test.orgName, test.repoName, test.branchName)
			assert.Equal(t, test.errWant, err)
		})
	}
}

func TestArchiveDirsRejectsTraversal(t *testing.T) {
	s := NewUploadService()
	bad := [][3]string{
		{"..", "r", "b"},
		{"o", "..", "b"},
		{"o", "r", ".."},
		{"o/../..", "r", "b"},
		{"", "r", "b"},
	}
	for _, b := range bad {
		_, err := s.MakeArchiveDirs("../assets_testing/", b[0], b[1], b[2])
		assert.Error(t, err, b)
		assert.Error(t, s.RemoveArchiveDirs("../assets_testing/", b[0], b[1], b[2]), b)
	}
	// branch with slashes is still allowed
	_, err := s.MakeArchiveDirs("../assets_testing/", "o", "r", "feature/x")
	assert.NoError(t, err)
	assert.NoError(t, s.RemoveArchiveDirs("../assets_testing/", "o", "r", "feature/x"))
}
