class Routerx < Formula
  desc "Self-hosted LLM gateway and token saver in a single Go binary"
  homepage "https://github.com/privateca/9routerx"
  version "1.13.1"
  license "MIT"

  on_macos do
    on_intel do
      url "https://github.com/privateca/9routerx/releases/download/v1.13.1/9routerx-darwin-amd64"
      sha256 "a92a440881a5970e1c0757ea5696d14392caedc34490a80add9e7648c61b2605"
    end

    on_arm do
      url "https://github.com/privateca/9routerx/releases/download/v1.13.1/9routerx-darwin-arm64"
      sha256 "18754ec365765546f5b7b4b896d65f6a5f53538b07471c26e06c03f18f107b49"
    end
  end

  on_linux do
    on_intel do
      url "https://github.com/privateca/9routerx/releases/download/v1.13.1/9routerx-linux-amd64"
      sha256 "343b8ac51f22e4c48a0a9513038e064b13a2635e013ddcbf711997ed07dfdb54"
    end

    on_arm do
      url "https://github.com/privateca/9routerx/releases/download/v1.13.1/9routerx-linux-arm64"
      sha256 "f43c8b7d640d342ae0ed145a0bfdfc51fb050ff54b2dd263e86ccc7d7624553d"
    end
  end

  def install
    bin.install "9routerx"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/9routerx version")
  end
end
