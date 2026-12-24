package loader

import (
	"errors"
	"fmt"
	"go/types"
	"runtime"
	"sort"
	"strings"

	"honnef.co/go/tools/go/buildid"
	"honnef.co/go/tools/lintcmd/cache"
)

// computeHash computes a package's hash. The hash is based on all Go
// files that make up the package, as well as the hashes of imported
// packages.
func computeHash(pkg *PackageSpec) (cache.ActionID, error) {
	key := cache.NewHash("package " + pkg.PkgPath)
	fmt.Fprintf(key, "goos %s goarch %s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Fprintf(key, "import %q\n", pkg.PkgPath)

	// Compute the hashes of all files making up the package. As an
	// optimization, we use the build ID that Go already computed for us,
	// because it is virtually identical to hashing all CompiledGoFiles. It is
	// also sensitive to the Go version declared in go.mod.
	//
	// Starting with Go 1.28, 'go list -export' produces files that contain only
	// export data and have no build ID, so we have to compute the hash ourselves.
	success := false
	if pkg.ExportFile != "" {
		id, err := getBuildid(pkg.ExportFile)
		if err == nil {
			if idx := strings.IndexRune(id, '/'); idx > -1 {
				fmt.Fprintf(key, "files %s\n", id[:idx])
				success = true
			}
		}
	}
	if !success {
		for _, f := range pkg.CompiledGoFiles {
			h, err := cache.FileHash(f)
			if err != nil {
				return cache.ActionID{}, err
			}
			fmt.Fprintf(key, "file %s %x\n", f, h)
		}
		if pkg.Module != nil {
			// The module specifies the language version, which affects how packages
			// are analyzed. We use the version reported by 'go list' instead of
			// hashing go.mod, because go.mod may only exist in an overlay.
			fmt.Fprintf(key, "goversion %q\n", pkg.Module.GoVersion)
		}
		if pkg.TypesSizes != nil {
			// Unlike the build ID, the files don't tell us the target architecture.
			// It affects the sizes of types, and thus the results of analyses, even
			// if the same files get built.
			fmt.Fprintf(key, "sizes %d %d\n",
				pkg.TypesSizes.Sizeof(types.Typ[types.Uintptr]),
				pkg.TypesSizes.Alignof(types.Typ[types.Int64]))
		}
	}

	imps := make([]*PackageSpec, 0, len(pkg.Imports))
	for _, v := range pkg.Imports {
		imps = append(imps, v)
	}
	sort.Slice(imps, func(i, j int) bool {
		return imps[i].PkgPath < imps[j].PkgPath
	})

	for _, dep := range imps {
		if dep.ExportFile == "" {
			fmt.Fprintf(key, "import %s \n", dep.PkgPath)
		} else {
			id, err := getBuildid(dep.ExportFile)
			if err == nil {
				fmt.Fprintf(key, "import %s %s\n", dep.PkgPath, id)
			} else {
				fh, err := cache.FileHash(dep.ExportFile)
				if err != nil {
					return cache.ActionID{}, err
				}
				fmt.Fprintf(key, "import %s %x\n", dep.PkgPath, fh)
			}
		}
	}
	return key.Sum(), nil
}

var errNoBuildid = errors.New("no build ID")

// buildidCache maps from files to their build IDs. Files without build IDs map
// to the empty string.
var buildidCache = map[string]string{}

func getBuildid(f string) (string, error) {
	if h, ok := buildidCache[f]; ok {
		if h == "" {
			return "", errNoBuildid
		}
		return h, nil
	}
	h, err := buildid.ReadFile(f)
	if err != nil {
		buildidCache[f] = ""
		return "", err
	}
	buildidCache[f] = h
	return h, nil
}
