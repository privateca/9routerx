#!/usr/bin/env bash
# 9RouterX — regenerate Formula/routerx.rb from version.json (SC-07).
# Usage: ./scripts/update-formula.sh [version]
set -euo pipefail
cd "$(dirname "$0")/.."
VERSION="${1:-$(cat VERSION)}"
command -v jq >/dev/null || { echo "jq is required" >&2; exit 1; }
if ! grep -q "\"latestVersion\": \"$VERSION\"" version.json; then
  echo "version.json does not advertise $VERSION; run this after the manifest is published" >&2
  exit 1
fi
url() { jq -r --arg k "$1" '.downloadUrls[$k]' version.json; }
sha() { jq -r --arg k "$1" '.sha256s[$k]' version.json; }
cat > Formula/routerx.rb <<EOF
class Routerx < Formula
  desc "Self-hosted LLM gateway and token saver in a single Go binary"
  homepage "https://github.com/yanstd888/9routerx"
  version "$VERSION"
  license "MIT"

  on_macos do
    on_intel do
      url "$(url darwin_amd64)"
      sha256 "$(sha darwin_amd64)"
    end

    on_arm do
      url "$(url darwin_arm64)"
      sha256 "$(sha darwin_arm64)"
    end
  end

  on_linux do
    on_intel do
      url "$(url linux_amd64)"
      sha256 "$(sha linux_amd64)"
    end

    on_arm do
      url "$(url linux_arm64)"
      sha256 "$(sha linux_arm64)"
    end
  end

  def install
    bin.install "9routerx"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/9routerx version")
  end
end
EOF
echo "Formula/routerx.rb updated to $VERSION"
