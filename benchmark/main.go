// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
// Single entry point so `go test ./benchmark/...` sees one main package:
// `go run ./benchmark` runs the runner, `go run ./benchmark mock` the mock upstream.
package main

import "os"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "mock" {
		os.Args = append(os.Args[:1], os.Args[2:]...)
		mockMain()
		return
	}
	runnerMain()
}
