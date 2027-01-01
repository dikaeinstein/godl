package app

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/dikaeinstein/godl/internal/version"
	"github.com/dikaeinstein/godl/test"
)

func TestListDownloadedBinaryArchives(t *testing.T) {
	tmpFile, tmpDir := test.CreateTempGoBinaryArchive(t, "1.13", "darwin", "arm64", "")
	defer tmpFile.Close()

	buffer := new(bytes.Buffer)
	ls := List{out: buffer}

	if err := ls.Run(tmpDir, version.SortAsc, 0); err != nil {
		t.Errorf("Error listing downloaded archive versions: %v", err)
	}

	require.Equal(t, "1.13\n", buffer.String())
}

func TestListDownloadedBinaryArchivesWithLimit(t *testing.T) {
	tmpFile, tmpDir := test.CreateTempGoBinaryArchive(t, "1.13", "darwin", "arm64", "")
	t.Cleanup(func() {
		tmpFile.Close()
	})

	tmpFile2, tmpDir := test.CreateTempGoBinaryArchive(t, "1.14", "darwin", "arm64", tmpDir)
	t.Cleanup(func() {
		tmpFile2.Close()
	})

	buffer := new(bytes.Buffer)
	ls := List{out: buffer}

	if err := ls.Run(tmpDir, version.SortAsc, 1); err != nil {
		t.Errorf("Error listing downloaded archive versions: %v", err)
	}

	require.Equal(t, "1.13\n", buffer.String())
}
