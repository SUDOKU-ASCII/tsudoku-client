# The app is two programs: the window (cmd/tsudoku-desktop), which mygo
# builds and packages, and the core (cmd/tsudoku-core), which carries the
# traffic, as root for the TUN. The core is built first into the
# platform's resources, where mygo ships and signs it with the app.

PLATFORMS ?= darwin/universal windows/amd64 windows/arm64 linux/amd64 linux/arm64
CORE      := CGO_ENABLED=0 go build -trimpath -ldflags "-s -w"

.PHONY: test core app clean

test:
	test -z "$$(gofmt -l .)"
	go vet ./...
	go tool mygo vet
	go test ./...

# resources/OS-ARCH/tsudoku-core, .exe on Windows; both architectures of
# macOS, which mygo makes one universal binary
core:
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; \
		[ $$arch = universal ] && archs="amd64 arm64" || archs=$$arch; \
		for a in $$archs; do \
			out=resources/$$os-$$a/tsudoku-core; [ $$os = windows ] && out=$$out.exe; \
			echo $$out; GOOS=$$os GOARCH=$$a $(CORE) -o $$out ./cmd/tsudoku-core || exit 1; \
		done; \
	done

# build/OS-ARCH/: the .app and .dmg, the installer, the packages
app: core
	go tool mygo build -platform "$$(echo $(PLATFORMS) | tr ' ' ,)"

clean:
	rm -rf build resources/*-*/
