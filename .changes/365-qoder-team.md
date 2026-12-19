### Added

- **Qoder Teams** (`qoder-team`, alias `qdteam`) as a third Qoder deployment, next to
  `qoder` and `qoder-cn`. It signs in through the Qoder CN account page and talks to the
  CN gateway, and its connection rows keep the organization label so a Teams account
  does not collide with the operator's personal Qoder CN account.

### Verification

- `go test -p 1 ./...` (split in two package sets), `go build ./...`
- `bun test src/lib/providers.test.ts` (19 pass)
- `go run ./tools/sitegen/providercount -write` (provider total 402 → 403, oauth 36 → 37)
