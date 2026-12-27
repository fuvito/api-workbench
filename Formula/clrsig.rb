class Clrsig < Formula
  desc "Contract Validation and Spec Conformance CLI"
  homepage "https://github.com/fuvito/api-workbench"
  version "0.31.0"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/fuvito/api-workbench/releases/download/v#{version}/clrsig-darwin-arm64"
      sha256 "e7ad7ee36c88708a9dd461e93bdcb7ceb5bac55f03f89de1d7db4845370e0f8f"
    else
      url "https://github.com/fuvito/api-workbench/releases/download/v#{version}/clrsig-darwin-amd64"
      sha256 "800e0cb4ebaf590adcd10a9d648ed6ac36197c5b88a82384243681d2f0b922cf"
    end
  end

  on_linux do
    url "https://github.com/fuvito/api-workbench/releases/download/v#{version}/clrsig-linux-amd64"
    sha256 "c4d5fabbe4b5093189e7b4e3056baaabf367173e514c066a0eb3e90da86c975f"
  end

  def install
    if OS.mac?
      arch = Hardware::CPU.arm? ? "arm64" : "amd64"
      bin.install "clrsig-darwin-#{arch}" => "clrsig"
    elsif OS.linux?
      bin.install "clrsig-linux-amd64" => "clrsig"
    end
  end

  test do
    system "#{bin}/clrsig", "--help"
  end
end
