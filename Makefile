GORELEASER = go tool -modfile=tools/go.mod goreleaser

.PHONY: release release-snapshot

release:
	$(GORELEASER) release --clean

release-snapshot:
	$(GORELEASER) release --snapshot --clean
