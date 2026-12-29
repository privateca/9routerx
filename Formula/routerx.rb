class Routerx < Formula
  desc "Self-hosted LLM gateway and token saver in a single Go binary"
  homepage "https://github.com/privateca/9routerx"
  version "1.13.0"
  license "MIT"

  on_macos do
    on_intel do
      url "https://github.com/privateca/9routerx/releases/download/v1.13.0/9routerx-darwin-amd64"
      sha256 "2223c859c534e27b31f1ee4dc21b7b9ecca2cb158c01b67114557b694ba2dfbb"
    end

    on_arm do
      url "https://github.com/privateca/9routerx/releases/download/v1.13.0/9routerx-darwin-arm64"
      sha256 "01df4ee7a9e65c97a4ae0294c1be4dc72a69e1e4a807c5f7f6e904855f042615"
    end
  end

  on_linux do
    on_intel do
      url "https://github.com/privateca/9routerx/releases/download/v1.13.0/9routerx-linux-amd64"
      sha256 "20563db7a3aae9fe373e85415d2fc4f101a9939ad825973651c0e62257c2ba51"
    end

    on_arm do
      url "https://github.com/privateca/9routerx/releases/download/v1.13.0/9routerx-linux-arm64"
      sha256 "c57dd0c8c1d68ddb5e204ae3dc55b4d8fe1dc416e07e01dac839ddf310cbf939"
    end
  end

  def install
    bin.install "9routerx"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/9routerx version")
  end
end
