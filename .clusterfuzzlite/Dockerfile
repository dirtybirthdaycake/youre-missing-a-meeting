# ClusterFuzzLite build image: OSS-Fuzz's Go builder, which ships a recent Go
# and the native-fuzzing (go test -fuzz) to libFuzzer bridge.
# Pinned by digest; Dependabot (docker, /.clusterfuzzlite) proposes updates.
FROM gcr.io/oss-fuzz-base/base-builder-go@sha256:d9b016b7e598a5eb005c642bf806ee1154fcc8e93655b57f62eea4d76d553325
COPY . $SRC/youre-missing-a-meeting
WORKDIR $SRC/youre-missing-a-meeting/desktop
COPY .clusterfuzzlite/build.sh $SRC/
