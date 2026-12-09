package internal

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/mod/sumdb/dirhash"
)

func Test_hashDir(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		desc        string
		nestedMod   string
		wantChanged bool
	}{
		{desc: "ordinary subdirectory", wantChanged: true},
		{desc: "nested Go module", nestedMod: "module example.com/plugin/subdir\n"},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			subdir := filepath.Join(root, "subdir")
			require.NoError(t, os.Mkdir(subdir, 0o700))
			require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/plugin\n"), 0o600))
			if test.nestedMod != "" {
				require.NoError(t, os.WriteFile(filepath.Join(subdir, "go.mod"), []byte(test.nestedMod), 0o600))
			}

			source := filepath.Join(subdir, "plugin.go")
			require.NoError(t, os.WriteFile(source, []byte("package subdir\nconst revision = 1\n"), 0o600))
			before, err := hashDir(root, "", dirhash.DefaultHash)
			require.NoError(t, err)

			require.NoError(t, os.WriteFile(source, []byte("package subdir\nconst revision = 2\n"), 0o600))
			after, err := hashDir(root, "", dirhash.DefaultHash)
			require.NoError(t, err)

			assert.Equal(t, test.wantChanged, before != after, "hash before edit: %q, after: %q", before, after)
		})
	}
}
