class Lazysota < Formula
  desc "Keyboard-driven terminal briefing for keeping up with AI and other fields"
  homepage "https://github.com/CLMNTGQ/lazysota"
  url "https://github.com/CLMNTGQ/lazysota/archive/b3e4573b4e8bfa7c8e5f4bf4283a1cf74ff170b4.tar.gz"
  version "0.6.1"
  sha256 "c8880cae54db91448acb6cabddda6e5b41e6c1b9406a065546c6b061ac1f6b31"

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
