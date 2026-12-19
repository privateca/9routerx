## Removed

- The `vx` and `vxp` aliases and their reverse entries no longer point at
  the removed vertex lanes.

## Verification

- `grep -rn '"vx"\|"vxp"\|vertex-partner\|"vertex"' --include='*.go' internal`
  leaves no alias or registry reverse-map hits; `dispatch_lane_test.go`
  still asserts that both vertex lanes are absent.
