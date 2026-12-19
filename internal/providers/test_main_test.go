package providers

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	_ = os.Setenv("COMMAND_CODE_VERSION_AUTO", "false")
	_ = os.Setenv("CODEX_CLIENT_VERSION_AUTO", "false")
	_ = os.Setenv("COMMANDCODE_GOAT_FEED_AUTO", "false")
	os.Exit(m.Run())
}
