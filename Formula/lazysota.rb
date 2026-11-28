class Lazysota < Formula
  desc "Keyboard-driven terminal briefing for keeping up with AI and other fields"
  homepage "https://github.com/CLMNTGQ/lazysota"
  url "https://github.com/CLMNTGQ/lazysota/archive/26ca24786c31ec116c2dab735f8dbd364a81cbae.tar.gz"
  version "0.2.0"
  sha256 "652cbc145dd2549889230418600082046625518caaa93103d0b0d00ac9a03575"

  depends_on "go" => :build

  def install
    ENV["CGO_ENABLED"] = "0"
    system "go", "build", *std_go_args(ldflags: "-s -w"), "."
  end

  test do
    assert_equal "LazySOTA #{version}\n", shell_output("#{bin}/lazysota --version")
  end
end
