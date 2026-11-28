class Lazysota < Formula
  desc "Keyboard-driven terminal briefing for keeping up with AI and other fields"
  homepage "https://github.com/CLMNTGQ/lazysota"
  url "https://github.com/CLMNTGQ/lazysota/archive/95758d44601452e3b8fe8755a5b41875c0b9fec2.tar.gz"
  version "0.4.1"
  sha256 "fe2c5ad9d74feecdeb8a7a6b4a64575dac64d21c3deb3a90547d7a79f903c420"

  depends_on "go" => :build

  def install
    ENV["CGO_ENABLED"] = "0"
    system "go", "build", *std_go_args(ldflags: "-s -w"), "."
  end

  test do
    assert_equal "LazySOTA #{version}\n", shell_output("#{bin}/lazysota --version")
  end
end
