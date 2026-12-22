### Fixed

- GHE Copilot credential renewal now carries the request's already-resolved egress (relay memo and multi-pool binding) across the connection rebuild, instead of resolving it a second time and advancing the pool cursor twice.
