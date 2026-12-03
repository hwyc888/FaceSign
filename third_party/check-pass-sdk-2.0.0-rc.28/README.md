# Check Pass SDK 2.0.0-rc.28 (FaceSign integration)

This directory records the exact Check Pass development package supplied for the FaceSign integration.

- Package: `check-pass-sdk-2.0.0-rc.28.zip`
- SHA-256: `4263987dabbefa38973b9e22e34dc7747ea4c86b79baa8e8f150ad400f069817`
- Product namespace used by FaceSign: `facesign`
- Hosted authority: `https://118.178.133.127:8888`
- Hosted Ed25519 receipt key is pinned in `internal/checkpasssdk/client/trusted_key.go`.

The Go client and protocol source are vendored under `internal/checkpasssdk` so normal FaceSign builds do not depend on downloading a Go module at build time. The existing signed offline-license flow remains available through `--offline-auth`, `--offline-request`, and `--offline-import`.

The online integration stores the customer card key locally only when the user selects “记住认证码”. Windows uses per-user DPAPI protection. Linux uses a private owner-only file (mode 0600); it is not encrypted by the OS keyring and should be protected by the host's account and disk security.

The SDK's short lease is not a permanent offline cache. The app must keep heartbeats running, stop protected work when `Allowed()` becomes false, and re-activate with the locally remembered card key after the hosted authority reports that an expired license has been renewed. A network failure never extends a lease.

The full original package was provided by the project owner. Only the Go SDK components required by FaceSign are integrated here; unrelated C#, Python, Node.js, Java bridges and examples are not included in the application build.
