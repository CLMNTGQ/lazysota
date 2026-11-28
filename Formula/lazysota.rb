class Lazysota < Formula
  desc "Keyboard-driven terminal briefing for keeping up with AI and other fields"
  homepage "https://github.com/CLMNTGQ/lazysota"
  url "https://github.com/CLMNTGQ/lazysota/archive/3806ff51168f641f5ddac0dee7cb3df3c17d4bd8.tar.gz"
  version "0.4.0"
  sha256 "a1eab34efb683e7df715450062ac7546e547fa5a979c8d8f45b0deba0cda6ef6"

  depends_on "go" => :build

  def install
    ENV["CGO_ENABLED"] = "0"
    system "go", "build", *std_go_args(ldflags: "-s -w"), "."
  end

  test do
    assert_equal "LazySOTA #{version}\n", shell_output("#{bin}/lazysota --version")
  end
end
