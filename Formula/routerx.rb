class Routerx < Formula
  desc "Self-hosted LLM gateway and token saver in a single Go binary"
  homepage "https://github.com/privateca/9routerx"
  version "1.12.0"
  license "MIT"

  on_macos do
    on_intel do
      url "https://github.com/privateca/9routerx/releases/download/v1.12.0/9routerx-darwin-amd64"
      sha256 "31f9152e3faf2303b1227a1d136dbb966650876967250d97535237e06b6c71b4"
    end

    on_arm do
      url "https://github.com/privateca/9routerx/releases/download/v1.12.0/9routerx-darwin-arm64"
      sha256 "db7a326a5f30652fc07bd4eecaf9f50722468ab033a3558da09d732bb1752233"
    end
  end

  on_linux do
    on_intel do
      url "https://github.com/privateca/9routerx/releases/download/v1.12.0/9routerx-linux-amd64"
      sha256 "298f9af327bdab54ef03ba80d893592e2f1d16a6d707718d76954add2d36cd32"
    end

    on_arm do
      url "https://github.com/privateca/9routerx/releases/download/v1.12.0/9routerx-linux-arm64"
      sha256 "232a479c81e394546bb28c9408375d83e0a159b37d922ce2178c1f92a4fe3728"
    end
  end

  def install
    bin.install "9routerx"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/9routerx version")
  end
end
