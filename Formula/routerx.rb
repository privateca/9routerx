class Routerx < Formula
  desc "Self-hosted LLM gateway and token saver in a single Go binary"
  homepage "https://github.com/privateca/9routerx"
  version "1.13.1"
  license "MIT"

  on_macos do
    on_intel do
      url "https://github.com/privateca/9routerx/releases/download/v1.13.0/9routerx-darwin-amd64"
      sha256 "b0949b3e55ed2a8d0d03051f9ae668595a2cd6134b3608d2a626230b50dab48f"
    end

    on_arm do
      url "https://github.com/privateca/9routerx/releases/download/v1.13.0/9routerx-darwin-arm64"
      sha256 "4726a2e5d3da9ef216151075ec606cc42c6728ff9655ed97afb2ee1f63a9f3dd"
    end
  end

  on_linux do
    on_intel do
      url "https://github.com/privateca/9routerx/releases/download/v1.13.0/9routerx-linux-amd64"
      sha256 "d9da6e67e584c9339134132828b0356d2815b59da5abefe99459a0d5b086bd05"
    end

    on_arm do
      url "https://github.com/privateca/9routerx/releases/download/v1.13.0/9routerx-linux-arm64"
      sha256 "d57b0c799f027ee210dda450f4668cd7d62d06101dbb4cd7c306bd272d1b56cb"
    end
  end

  def install
    bin.install "9routerx"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/9routerx version")
  end
end
