### Fixed

- Connection probes no longer fall through to the connection proxy or the host's own egress when the bound proxy pool has no usable URL; the probe reports the pool problem instead.
