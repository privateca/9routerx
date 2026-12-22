## Fixed
- `/api/metrics` now exports `routerx_uptime_seconds` and `routerx_build_info{version=...}` from process start, instead of an empty body before the first forwarded request.

## Notes
- Prometheus metric names must start with a letter or underscore, so the requested `9routerx_*` prefix is not usable; `routerx_*` is used instead of the client's silent `_routerx_*` rewrite.
