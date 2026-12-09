# Changelog

All notable changes to this project are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and versioning follows [Semantic Versioning](https://semver.org/).

## [1.1.0] - 2026-12-09

### Added
- Go: tests for known places, every bundled cell, data quality (plain English names, no `Unknown` state, valid pincodes), result aliasing and concurrent cache resets.

### Changed
- Go: pure Go. Moved from `uber/h3-go/v3` (cgo) to `uber/h3-go/v4` v4.6.0, so no C toolchain is needed and `CGO_ENABLED=0` builds work. Output is identical to v1.0.x (checked on 3M+ lookups on arm64 and amd64). Lookups are about 2.5x faster with fewer allocations.
- Go: minimum Go version is now 1.24.
- Go: package flattened into `lakhua.go` and `store.go`. Public API unchanged.
- Data (all SDKs): Arunachal Pradesh and Delhi cells now carry their state; they were `Unknown`.
- Data (all SDKs): names are plain English ASCII. Broken text encoding fixed (77 entries). City names in Chinese or other non-Latin scripts, and `Unknown` cities, now use the English district name (`Gandhidham Taluka` becomes `Gandhidham`). Accents folded (`Farrukhābād` becomes `Farrukhabad`).
- Data (all SDKs): removed 249 cells outside Indian administered areas or at sea (Nepal, Bangladesh, Bhutan, Myanmar, Tibet, Pakistan, PoK, Aksai Chin), which returned foreign names with state `Unknown`. Points there now return no result, or the nearest Indian parent cell when fallback is on.

### Fixed
- Go: data files are embedded with `go:embed`. `Geocode` no longer returns `nil` in binaries built with `-trimpath` or run without the Go module cache, such as multi-stage Docker images.
- Go: results no longer share `District`/`Pincode` pointers with the in-memory store. Mutating a result used to change the data for every caller.
- Go: `ClearStoreCache` no longer races with concurrent lookups.
- Go: corrupt embedded data now panics on first load instead of silently returning `nil` for every lookup.

## [1.0.0] - 2026-02-21

### Added
- Expanded docs in `docs/` (`getting-started`, `architecture`, `contributing`, `faq`).
- Improved root and SDK READMEs with clearer positioning, runtime compatibility notes, comparison guidance, and usage boundaries.
- Added explicit data-source and indexing attribution for Uber H3 and OpenStreetMap contributors in project docs.

### Changed
- JavaScript geocoder now returns `null` for out-of-range coordinates instead of allowing invalid H3 conversion.
- JavaScript tests now cover out-of-range coordinate handling.

---

## How to maintain this file

For every PR/feature/fix:

1. Add a short bullet under `## [Unreleased]`.
2. Place entries in one of these buckets:
   - `Added`
   - `Changed`
   - `Fixed`
   - `Removed`
   - `Security` (if relevant)
3. Keep bullets user-facing (what changed, not implementation internals).

When releasing:

1. Create a new section:
   - `## [x.y.z] - YYYY-MM-DD`
2. Move all `Unreleased` bullets into that version.
3. Reset `## [Unreleased]` with empty buckets (or remove empty buckets).
4. Ensure versions match package/module versions in:
   - `libs/javascript/package.json`
   - `libs/python/pyproject.toml`
   - `libs/go` release/tag strategy


