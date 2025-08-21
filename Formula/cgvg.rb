# Homebrew Formula for cgvg
# This would go in a separate tap repository: https://github.com/dcai/homebrew-tap

class Cgvg < Formula
  desc "Fast code search with indexed results and quick file opening"
  homepage "https://github.com/dcai/cgvg"
  url "https://github.com/dcai/cgvg/archive/v1.0.0.tar.gz"
  sha256 "REPLACE_WITH_ACTUAL_SHA256"
  license "MIT"

  depends_on "go" => :build
  depends_on "ripgrep"

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w"), "./cmd/cg"
    bin.install "cg"
  end

  test do
    # Test that the binary runs and shows help
    assert_match "Search for pattern in codebase", shell_output("#{bin}/cg 2>&1", 1)
    
    # Test that ripgrep is available
    system "rg", "--version"
  end
end
