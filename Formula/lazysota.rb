class Lazysota < Formula
  desc "Keyboard-driven terminal briefing for keeping up with AI and other fields"
  homepage "https://github.com/CLMNTGQ/lazysota"
  url "https://github.com/CLMNTGQ/lazysota/archive/66555c188448b5969a708977a7fa1e4efbab4d2a.tar.gz"
  version "0.5.0"
  sha256 "ae79925670a94ce000aa7577353a5a540309bffc4dbee27db697c45bea3b61c1"

  depends_on "go" => :build

  def install
    ENV["CGO_ENABLED"] = "0"
    system "go", "build", *std_go_args(ldflags: "-s -w"), "."
  end

  test do
    assert_equal "LazySOTA #{version}\n", shell_output("#{bin}/lazysota --version")
  end
end
