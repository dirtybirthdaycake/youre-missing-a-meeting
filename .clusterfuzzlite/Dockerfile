# ClusterFuzzLite build image: OSS-Fuzz's Go builder, which ships a recent Go
# and the native-fuzzing (go test -fuzz) to libFuzzer bridge.
# Pinned by digest; Dependabot (docker, /.clusterfuzzlite) proposes updates.
FROM gcr.io/oss-fuzz-base/base-builder-go@sha256:6ff90cb6a48d67fd9cd0129ddf9b2e38270c22795c2d33f67fc0a703b948dc11
COPY . $SRC/youre-missing-a-meeting
WORKDIR $SRC/youre-missing-a-meeting/desktop
COPY .clusterfuzzlite/build.sh $SRC/
