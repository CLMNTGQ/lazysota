class Lazysota < Formula
  desc "Keyboard-driven terminal briefing for keeping up with AI and other fields"
  homepage "https://github.com/CLMNTGQ/lazysota"
  url "https://github.com/CLMNTGQ/lazysota/archive/f0327c232e1e933e048cca3932a4cbeb17385f14.tar.gz"
  version "0.1.0"
  sha256 "966b5b03acb7111dfd8f5f0a23555b033212be2e1d712eb359f9b2e69b40c4c0"

  depends_on "go" => :build

  def install
    ENV["CGO_ENABLED"] = "0"
    system "go", "build", *std_go_args(ldflags: "-s -w"), "."
  end

  test do
    assert_match "interface language (en or fr)", shell_output("#{bin}/lazysota -h 2>&1")
  end
end
