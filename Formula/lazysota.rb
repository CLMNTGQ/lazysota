class Lazysota < Formula
  desc "Keyboard-driven terminal briefing for keeping up with AI and other fields"
  homepage "https://github.com/CLMNTGQ/lazysota"
  url "https://github.com/CLMNTGQ/lazysota/archive/c1e9bfeeadd7d09bc712796a3c506124d32ac510.tar.gz"
  version "0.3.2"
  sha256 "0c7b42f07881ad7bda1688327623699abf5d493c30fbfd5c67f7ffa56a0b1cea"

  depends_on "go" => :build

  def install
    ENV["CGO_ENABLED"] = "0"
    system "go", "build", *std_go_args(ldflags: "-s -w"), "."
  end

  test do
    assert_equal "LazySOTA #{version}\n", shell_output("#{bin}/lazysota --version")
  end
end
