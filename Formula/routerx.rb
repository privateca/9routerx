class Routerx < Formula
  desc "Self-hosted LLM gateway and token saver in a single Go binary"
  homepage "https://github.com/yanstd888/9routerx"
  version "1.9.0"
  license "MIT"

  on_macos do
    on_intel do
      url "https://github.com/yanstd888/9routerx/releases/download/v1.9.0/9routerx-darwin-amd64"
      sha256 "f914af1db47237c473fd19716bb8bc27e5bd6f55b12f37470bfeadbd1789874e"
    end

    on_arm do
      url "https://github.com/yanstd888/9routerx/releases/download/v1.9.0/9routerx-darwin-arm64"
      sha256 "3072ed521a0400194c35ffdf04b1fe2341710f796d0a4467d2734ddc39d87eb6"
    end
  end

  on_linux do
    on_intel do
      url "https://github.com/yanstd888/9routerx/releases/download/v1.9.0/9routerx-linux-amd64"
      sha256 "5bf8dde0edc43cfa48922a30c29bf938b978ff6531930c952ebb8d69e8e657a5"
    end

    on_arm do
      url "https://github.com/yanstd888/9routerx/releases/download/v1.9.0/9routerx-linux-arm64"
      sha256 "5847c2cfb1d673a250ab16c9c7728917bbcc1ff9c033522c4ce3b4f9b88c6695"
    end
  end

  def install
    os = OS.mac? ? "darwin" : "linux"
    arch = Hardware::CPU.arm? ? "arm64" : "amd64"
    bin.install "9routerx-#{os}-#{arch}" => "9routerx"
    (bin/"9routerx").chmod(0755)
  end

  test do
    assert_match "9routerx", shell_output("#{bin}/9routerx --help")
  end
end
