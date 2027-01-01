# Releasing

**Purpose:** Produce a verified, traceable GitHub Release from a reviewed merge commit.

---

## Version and commit flow

Keep `dev` as the permanent working branch. Start each release at the previous verified merge on `main`. Releases use stable tags `vX.Y.Z`. Branches, tags and assets must agree:

1. **Certify locally:** `go run ./tools/verify`, `go test -race ./...`, `bash tools/package.sh vX.Y.Z /tmp/praxis-dist`, and `bash tools/installer/smoke.sh local vX.Y.Z /tmp/praxis-dist`.
2. **Document:** update user-facing docs and guards for any behavior or content change.
3. **Commit once:** one authored commit with a versioned title, categorized changes, verification evidence and discipline notes. Keep the working tree clean.
4. **Review:** push only the working branch. Open one PR against `main` with exactly that commit and title. Verify the PR head, wait for required CI, then submit one `COMMENTED` review containing only the exact commit title.
5. **Merge:** merge with a merge commit. Verify the PR merge SHA against `origin/main`, its second parent against the reviewed head, and its tree against the certified tree.
6. **Sync:** fast-forward the working branch to merged `main` and push it. No extra commit is allowed between review and tagging.
7. **Tag:** tag that merge SHA, push only the tag, and let the Release workflow publish. Do not create issues.

## Release workflow

`.github/workflows/release.yml` runs on pushed `v*` tags with read permissions at workflow level. Publishing permissions (`contents: write`, `id-token: write`, `attestations: write`) exist only on the `publish` job.

1. **Validate:** the reusable `.github/workflows/validate.yml` certifies on minimum Neovim 0.13.0 and stable Neovim with Go 1.27.x (`check-latest: true`).
2. **Release commit check:** `tools/release-check.sh` refuses tags that are not two-parent merge commits on `origin/main` whose tree matches the reviewed second parent.
3. **Package:** `tools/package.sh vX.Y.Z dist` builds and certifies `praxis-vX.Y.Z-linux-amd64.tar.gz`, `checksums.txt` and `install.sh`. The archive is deterministic and contains the root-level plugin layout, docs and binary. Extracted executable, version, CLI help, doctor, lazy plugin loading, engine pairing and full standalone/plugin certification are checked. The installer smoke then verifies checksums, generated help tags, native package links and progress preservation.
4. **Local smoke:** `tools/installer/smoke.sh local vX.Y.Z dist` installs from local assets through a piped `install.sh`, checks lazy plugin startup and engine pairing, uninstalls offline and verifies progress preservation.
5. **Attestation:** `actions/attest-build-provenance@v4` attests `dist/*`.
6. **Draft and verify:** `gh release create --draft --verify-tag --latest=true` uploads the three assets. The job downloads the draft, compares `checksums.txt` byte-for-byte and verifies checksums.
7. **Publish:** `gh release edit --draft=false --latest=true`, then confirms the release is published, marked latest and has exactly three assets.
8. **Public verification:** `tools/installer/smoke.sh public vX.Y.Z` downloads `install.sh` anonymously from the public release, installs both frontends, verifies the plugin and runtime, uninstalls offline and confirms progress survives.

The release assets are exactly:

- `praxis-vX.Y.Z-linux-amd64.tar.gz`
- `checksums.txt` (covers the archive and `install.sh`)
- `install.sh`

No Actions artifact upload is used; the draft GitHub Release is the single handoff.

## Post-release checks

Confirm the tag points at the merge SHA, both `main` and the release branch agree, and the release is public and latest:

```bash
gh release view vX.Y.Z --json isDraft,tagName,assets
gh api repos/divijg19/Praxis/releases/latest --jq .tag_name
gh attestation verify praxis-vX.Y.Z-linux-amd64.tar.gz --repo divijg19/Praxis
```

Verify the anonymous installer path works from a clean home and then verify checksums and uninstall preservation:

```bash
curl -fsSL https://github.com/divijg19/Praxis/releases/download/vX.Y.Z/install.sh | sh -s -- --both --yes --version vX.Y.Z
```

A release is complete only when the public release assets, attestation, public installation and post-uninstall progress preservation are verified. If any release step fails, fix the workflow or source in a new reviewed commit and release a new tag; never rewrite published history.
