# On desktops the app is two programs: the window (cmd/tsudoku-client),
# which mygo builds and packages, and the core (cmd/tsudoku-core), which
# carries the traffic, as root for the TUN. The core is built first into
# the platform's resources, where mygo ships and signs it with the app.
# On Android the core runs inside the app, through VpnService.

PLATFORMS      ?= darwin/universal windows/amd64 windows/arm64 linux/amd64 linux/arm64 android/arm64
export GOFLAGS := -tags=with_gvisor
CORE           := CGO_ENABLED=0 go build -trimpath -ldflags "-s -w"

.PHONY: test core app clean

test:
	test -z "$$(gofmt -l .)"
	go vet ./...
	go tool mygo vet
	go test ./...

# resources/OS-ARCH/tsudoku-core, .exe on Windows; both architectures of
# macOS, which mygo makes one universal binary; none on Android
core:
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; \
		if [ $$os = android ]; then continue; fi; \
		[ $$arch = universal ] && archs="amd64 arm64" || archs=$$arch; \
		for a in $$archs; do \
			out=resources/$$os-$$a/tsudoku-core; [ $$os = windows ] && out=$$out.exe; \
			echo $$out; GOOS=$$os GOARCH=$$a $(CORE) -o $$out ./cmd/tsudoku-core || exit 1; \
		done; \
	done

# build/OS-ARCH/ and build/android/: the .app and .dmg, the installer, the packages, the .apk
app: core
	go tool mygo build -platform "$$(echo $(PLATFORMS) | tr ' ' ,)"

clean:
	rm -rf build .mygo resources/*-*/
