# Signing the Linux downloads

**Status:** Done (2026-12-12), proved by the pre-releases v0.28.9-rc.1 and rc.2: `sign-linux` signed each file, the "Smoke — Linux signatures" job and a by-hand `cosign verify-blob` verified them, and a changed file failed. The user-facing documents (README, getting-started, user guide, CS-GAP-022, now "No APT repository for Linux") changed in v0.28.9, the first stable release that carries signatures. Backlog: B-035 (signed builds, the Linux part), known gap CS-GAP-022 in `apps/desktop/wails/help/what-we-check.md`, `docs/process/path-to-1.0.md` criterion 6.

## 1. Summary

The macOS and Windows downloads are signed by the release. The Linux ones (the `.deb`, the `.tar.gz`, the plain desktop `clrsig` and the `clrsig-linux-amd64` CLI) are not: a user can only compare each with its `.sha256` file, and that file comes from the same place as the download, so it proves the download was not damaged, not that the project made it.

Linux has no system check like Gatekeeper or SmartScreen, so "signed" there means: **a signature is published next to each file, and a user or a tool can verify who made it**. This proposal adds that with **Sigstore keyless signing** from the release workflow, with no key to store, and leaves a signed **APT repository** (where `apt` verifies for you) as a later phase with its own proposal.

## 2. Goals / non-goals

- **Goals:** (1) every Linux file of a release has a signature that proves it was built by this repository's release workflow for that tag; (2) the post-release smoke verifies the signatures the way a user would; (3) the documents say how to verify, and CS-GAP-022 is closed or reduced to "no APT repository".
- **Non-goals (this proposal):** an APT repository, an RPM repository, signing the macOS or Windows files again (they are signed natively), Flatpak, AppImage, reproducible builds (a separate 1.0 item), and a long-lived GPG key.

## 3. Requirement review

- **Consistent with** `CLAUDE.md`: no change to a project file format, no change to the Go core, the CLI surface or a JSON report. It touches `release.yml`, `smoke.yml`, and documents.
- **Dependency:** the signing step uses the `sigstore/cosign-installer` action and the `cosign` program, **in the release workflow only**; it is not a dependency of the product. The tech-stack list covers GitHub Actions and GitHub Releases; a signing tool in the pipeline is new, so it needs the owner's approval (open decision 1).
- **Privacy:** keyless signing records each signature, with the repository and workflow name as identity, in Sigstore's **public** transparency log (Rekor). The repository is public and the names are already public, but the log entry cannot be deleted. Open decision 2.
- **Size:** small to medium: one new job, one change to `publish`, smoke checks, documents, a guard test change. No application release is needed to build it, but it is first proved by the next release (a tag run cannot be started by hand, as with the Windows signing).
- **Not unnecessary:** a `.sha256` next to the file adds nothing against someone who replaces the release; a signature tied to the workflow identity does. A smaller alternative, signing only a `SHA256SUMS` file, signs one file instead of eight and is considered in open decision 3.

## 4. Design

**Signing job.** A new job `sign-linux` in `release.yml` waits for the Linux build jobs and `check-notes`, downloads their artifacts, and signs each Linux file with `cosign sign-blob --yes --bundle <file>.sigstore.json <file>`. It has `permissions: id-token: write` and `contents: read`, nothing else, and **the only other job with `id-token: write` is the Windows signing job**. It uploads the bundles as one artifact. `publish` waits for it, downloads the bundles and attaches them to the release.

**What is signed.** `clear-signal_<version>_amd64.deb`, `clear-signal-linux-amd64.tar.gz`, the desktop `clrsig` and `clrsig-linux-amd64`; the `.sha256` files are not signed (the signature covers the file). A bundle is one file, `<name>.sigstore.json`, holding the signature, the short-lived certificate and the log proof, so it verifies without a network call to a key server.

**Verification, as a user does it** (documented in the README, the CI guide and the release process):

```
cosign verify-blob \
  --bundle clear-signal_0.29.0_amd64.deb.sigstore.json \
  --certificate-identity-regexp '^https://github.com/fuvito/api-workbench/\.github/workflows/release\.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  clear-signal_0.29.0_amd64.deb
```

This proves the file was signed by the `release.yml` workflow of this repository on a version tag. It needs `cosign` on the user's machine; installing the package without verifying keeps working as today.

**Smoke.** The Linux job of `smoke.yml` downloads a file and its bundle and runs the command above. A missing or wrong signature fails the post-release smoke (red release run, nothing undone).

**Documents.** README (the Linux paragraph says the files are signed with Sigstore and how to verify, and no longer says they are unsigned), `docs/guides/cli/getting-started.md`, `docs/process/release-process.md` and `manual-steps.md` (what the signing relies on, no secrets to keep), the user guide's install section, and `what-we-check.md` (CS-GAP-022 becomes "no APT repository: `apt` does not verify the package itself").

**Guard.** `TestWindowsDownloadsComeOnlyFromTheSigningWorkflow` counts `id-token: write` and expects one; it changes to expect exactly two (`release-windows` and `sign-linux`) and a new test checks that `publish` waits for `sign-linux` and lists the bundles.

## 5. Phasing and acceptance criteria

1. **Sign on a pre-release.** `sign-linux` runs on `v0.x.y-rc.1`; the release holds a bundle for each Linux file; `cosign verify-blob` with the command above succeeds on the owner's Linux machine and fails for a changed file.
2. **Smoke and documents.** The smoke job verifies the bundles; the documents and CS-GAP-022 are updated; the guard test is changed.
3. **(Later, own proposal)** an APT repository signed with a GPG key, so `apt install` verifies the package without cosign.

Phases 1 and 2 are built together and proved by one pre-release.

## 6. Testing

Tests: the guard tests above (job layout, permissions, the files named). Real proof: a pre-release tag, then the verify command by hand and in the smoke. A tampered copy must fail verification (checked once by hand).

## 7. Documentation impact

README, `docs/guides/cli/getting-started.md`, the user guide (install), `docs/process/release-process.md`, `docs/process/manual-steps.md`, `docs/process/path-to-1.0.md` (criterion 6), `what-we-check.md` (CS-GAP-022), the engineering changelog. `format-spec.md` does not change.

## 8. Risks

- **A signing outage** (Sigstore's public service) fails the release. Mitigation: the job is re-runnable; the build jobs are not repeated.
- **Users do not verify.** A signature helps only those who check it. Mitigation: the documents say how, in one command; the APT phase is what makes verification automatic.
- **Identity too broad or too narrow:** the certificate identity names `release.yml` on a `v*` tag. A renamed workflow or a changed tag pattern breaks every user's verify command. Mitigation: the guard test pins the workflow name; the release process says a rename needs a note in the release.
- **Public log entry** (section 3).
- **Another dependency in the pipeline.** Mitigation: the action is pinned by commit hash like the signing actions of the Windows workflow.

## 9. Open decisions

1. **May the release workflow use `sigstore/cosign-installer` and `cosign` (pipeline only)?** Recommendation: yes; it is the smallest way to sign without keeping a key.
2. **Is a public transparency-log entry acceptable?** Recommendation: yes; the repository and workflow are public already. The alternative, a GPG key, avoids the public log but needs a secret to protect and rotate.
3. **Sign each file, or only one `SHA256SUMS` file?** Recommendation: each file, so one download verifies by itself. Signing one checksum file means two steps for a user (verify the list, then compare the hash).
4. **Verify with `cosign`, or with GitHub's `gh attestation verify`?** Recommendation: `cosign` bundles, which verify offline with one tool. `gh attestation` ties the user to the GitHub CLI and the GitHub API; I have not checked whether it needs a login for a public repository.

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-11 | Proposed | Claude, for the owner |
| 2026-12-11 | Accepted with the recommendations: `cosign` and its installer action in the pipeline only; a public transparency-log entry is acceptable; each file is signed; verify with `cosign` | Owner |
| 2026-12-11 | Built: job `sign-linux` (cosign v3.1.6, installer action pinned by commit hash), bundles attached by `publish`, smoke job `linux-signatures` (every file verifies, a changed copy does not), guard tests. The README, user guide, getting-started and CS-GAP-022 are **not** changed yet: they say "signed" in the release that has the signatures, so they never point at files that do not exist | Claude |
