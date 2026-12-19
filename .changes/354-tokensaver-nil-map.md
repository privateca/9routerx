## Fixed
- tokensaver: `InjectSystemPromptClaude` no longer panics (`assignment to entry in nil map`) on a `null` request body; it returns the body unchanged like the unsupported-shape branch.

## Verification
- Regression test covers `null`, ` null `, `\nnull\n`; proof by removal shows the panic without the guard; full package suite + vet clean.
