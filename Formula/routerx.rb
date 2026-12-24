class Routerx < Formula
  desc "Self-hosted LLM gateway and token saver in a single Go binary"
  homepage "https://github.com/yanstd888/9routerx"
  version "1.12.0"
  license "MIT"

  on_macos do
    on_intel do
      url "https://github.com/yanstd888/9routerx/releases/download/v1.12.0/9routerx-darwin-amd64"
      sha256 "e52131bcae6ec818f7a1c6c8fbb36b982ca44ed0d7006a714e3f057380999a0d"
    end

    on_arm do
      url "https://github.com/yanstd888/9routerx/releases/download/v1.12.0/9routerx-darwin-arm64"
      sha256 "31388da6c31cd23e99a0c95147e9b342184927925d25b9565dcbc774e9d4364f"
    end
  end

  on_linux do
    on_intel do
      url "https://github.com/yanstd888/9routerx/releases/download/v1.12.0/9routerx-linux-amd64"
      sha256 "044c4f4e7d3b039f612eac9ce89cd7a4f36254a8a9c4ef6f44e130da5d8817a3"
    end

    on_arm do
      url "https://github.com/yanstd888/9routerx/releases/download/v1.12.0/9routerx-linux-arm64"
      sha256 "f275560ea17e0063a8dc114c9e937d5facea4d68bbc9b5354c5d6569afd4f7e8"
    end
  end

  def install
    bin.install "9routerx"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/9routerx version")
  end
end
