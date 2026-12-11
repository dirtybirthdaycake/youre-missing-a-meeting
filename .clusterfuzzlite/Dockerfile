# ClusterFuzzLite build image: OSS-Fuzz's Go builder, which ships a recent Go
# and the native-fuzzing (go test -fuzz) to libFuzzer bridge.
# Pinned by digest; Dependabot (docker, /.clusterfuzzlite) proposes updates.
FROM gcr.io/oss-fuzz-base/base-builder-go@sha256:09aa2a034d12b1300ceb22e8b5daadce1d20d6d781cfa76513116c14a337cda4
COPY . $SRC/youre-missing-a-meeting
WORKDIR $SRC/youre-missing-a-meeting/desktop
COPY .clusterfuzzlite/build.sh $SRC/
