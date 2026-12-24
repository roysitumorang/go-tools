package loader

import (
	"go/types"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/packages"
	"honnef.co/go/tools/lintcmd/cache"
)

// TestComputeHashNoBuildid tests hashing of packages whose export files have no
// build IDs, as is the case since Go 1.28.
func TestComputeHashNoBuildid(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(data), 0o666); err != nil {
			t.Fatal(err)
		}
		return path
	}
	src1 := write("a.go", "package a")
	src2 := write("b.go", "package a; func F() {}")
	export := write("export", "indexed export data without a build ID")

	hash := func(src, goversion, arch string) cache.ActionID {
		t.Helper()
		h, err := computeHash(&PackageSpec{
			PkgPath:         "example.com/a",
			CompiledGoFiles: []string{src},
			ExportFile:      export,
			TypesSizes:      types.SizesFor("gc", arch),
			// The go.mod file only exists in an overlay.
			Module: &packages.Module{GoMod: filepath.Join(dir, "go.mod"), GoVersion: goversion},
		})
		if err != nil {
			t.Fatal(err)
		}
		return h
	}

	base := hash(src1, "1.28", "amd64")
	if hash(src1, "1.28", "amd64") != base {
		t.Error("hash isn't deterministic")
	}
	if hash(src2, "1.28", "amd64") == base {
		t.Error("hash doesn't depend on source files")
	}
	if hash(src1, "1.27", "amd64") == base {
		t.Error("hash doesn't depend on language version")
	}
	if hash(src1, "1.28", "386") == base {
		t.Error("hash doesn't depend on target architecture")
	}
}
