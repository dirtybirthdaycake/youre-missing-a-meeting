#!/bin/bash -eu
# Builds every native Go fuzz target (func FuzzXxx(f *testing.F) in a
# _test.go file) under desktop/ as a libFuzzer binary, so new targets are
# fuzzed with no change here. Packages that pull in Fyne are skipped: they
# need CGo and the GL/X11 headers, which this image does not have.
# Each binary is named <package dir with _ for />_<FuzzXxx>.

module=$(go list -m)
# The libFuzzer bridge's stand-in for testing.F; only this image's copy of
# go.mod changes.
go get github.com/AdamKorcz/go-118-fuzz-build/testing
count=0
while IFS= read -r dir; do
  pkg="${module}/${dir#./}"
  if go list -deps "$pkg" | grep -q '^fyne.io/'; then
    echo "skipping $pkg: it depends on Fyne"
    continue
  fi
  prefix=$(echo "${dir#./}" | tr '/' '_')
  for fn in $(grep -ho '^func Fuzz[A-Za-z0-9_]*(f \*testing\.F)' "$dir"/*_test.go | sed 's/^func \([A-Za-z0-9_]*\).*/\1/' | sort -u); do
    echo "building ${prefix}_${fn} from $pkg"
    compile_native_go_fuzzer "$pkg" "$fn" "${prefix}_${fn}"
    count=$((count + 1))
  done
done < <(grep -rl --include='*_test.go' '^func Fuzz[A-Za-z0-9_]*(f \*testing\.F)' . | xargs -r -n1 dirname | sort -u)

echo "built $count fuzz targets"
