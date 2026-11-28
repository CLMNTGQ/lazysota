class Lazysota < Formula
  desc "Keyboard-driven terminal briefing for keeping up with AI and other fields"
  homepage "https://github.com/CLMNTGQ/lazysota"
  url "https://github.com/CLMNTGQ/lazysota/archive/ba1ba529ca39d15fa4f93571d2e1435f46e287fe.tar.gz"
  version "0.3.1"
  sha256 "7b02100e4e9163b0d2d25f2b7f50e6df2b168fa899e0f8d6deeb595a640a33d4"

  depends_on "go" => :build

  def install
    ENV["CGO_ENABLED"] = "0"
    system "go", "build", *std_go_args(ldflags: "-s -w"), "."
  end

  test do
    assert_equal "LazySOTA #{version}\n", shell_output("#{bin}/lazysota --version")
  end
end
