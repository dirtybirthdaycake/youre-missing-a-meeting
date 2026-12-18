# ClusterFuzzLite build image: OSS-Fuzz's Go builder, which ships a recent Go
# and the native-fuzzing (go test -fuzz) to libFuzzer bridge.
# Pinned by digest; Dependabot (docker, /.clusterfuzzlite) proposes updates.
FROM gcr.io/oss-fuzz-base/base-builder-go@sha256:4f1b29681a20534bf9f387417a754f1e35958e0a73e2873fbeb7cd289e0519d4
COPY . $SRC/youre-missing-a-meeting
WORKDIR $SRC/youre-missing-a-meeting/desktop
COPY .clusterfuzzlite/build.sh $SRC/
