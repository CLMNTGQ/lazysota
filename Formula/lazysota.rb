class Lazysota < Formula
  desc "Keyboard-driven terminal briefing for keeping up with AI and other fields"
  homepage "https://github.com/CLMNTGQ/lazysota"
  url "https://github.com/CLMNTGQ/lazysota/archive/aef2689ea89fa1649e4f19192fe8a1f33342416e.tar.gz"
  version "0.6.0"
  sha256 "9c6a763fb3c3aeed8af4e725c967ccf016c4481601936cc160c208b64803b500"

  depends_on "go" => :build
  depends_on "poppler"

  def install
    ENV["CGO_ENABLED"] = "0"
    system "go", "build", *std_go_args(ldflags: "-s -w"), "."
  end

  test do
    assert_equal "LazySOTA #{version}\n", shell_output("#{bin}/lazysota --version")
  end
end
