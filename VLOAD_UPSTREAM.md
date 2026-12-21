# sing-box 1.14.7 compatibility

This branch merges upstream sing-mux `bc4e03cf6f04`, the exact dependency pinned by sing-box v1.14.7, into vload's `release/v1.4.25` baseline. It preserves the 12-second Yamux keepalive interval, the unchanged default write timeout, and completion of lazy handshakes before the dial context is canceled.

Upstream's abandoned-dial cancellation, stream accounting, h2mux fixes, and dependency updates are retained. The public module path remains `github.com/sagernet/sing-mux`; consumers use a Go module replacement to this fork.

The Android application carries additional patches in its own build scripts. Those patches are not automatically incorporated or validated by this fork update. Refresh and audit that patch stack during the separate Android upgrade.

Validation: `go test ./...` on Windows and `go test -race ./...` on Linux, including blocked lazy-handshake cancellation and keepalive timeout regression coverage.

## sing-box 1.14.9

The exact upstream 1.14.9 tag still declares bc4e03cf6f04. No runtime source changes are required. Revalidate native and Linux race coverage for this checkpoint; keep the lazy-handshake and keepalive regressions and the separate Android application patches.

## sing-box 1.14.10

Upstream still pins bc4e03cf6f04. The runtime source stays unchanged. The compatibility workflow runs Go tests on Windows and Linux and race tests on Linux.
