# ClusterFuzzLite build image: OSS-Fuzz's Go builder, which ships a recent Go
# and the native-fuzzing (go test -fuzz) to libFuzzer bridge.
# Pinned by digest; Dependabot (docker, /.clusterfuzzlite) proposes updates.
FROM gcr.io/oss-fuzz-base/base-builder-go@sha256:9dfcd383d10d8491a48d579af13918ef7818cf92cefc22924fe021ec6d14f638
COPY . $SRC/youre-missing-a-meeting
WORKDIR $SRC/youre-missing-a-meeting/desktop
COPY .clusterfuzzlite/build.sh $SRC/
