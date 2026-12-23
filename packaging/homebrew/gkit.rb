# typed: false
# frozen_string_literal: true

class Gkit < Formula
  desc "Fast, zero-dependency, cross-platform Git workflow CLI written in Go"
  homepage "https://haoyinag.github.io/gkit/"
  version "0.2.1"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/haoyinag/gkit/releases/download/v#{version}/gkit_#{version}_darwin_arm64.tar.gz"
      sha256 "6f983832fcb01e73ee6a5f01d714dc0702f55d0cb95df4d367ff7e40620d9ca6"
    end
    on_intel do
      url "https://github.com/haoyinag/gkit/releases/download/v#{version}/gkit_#{version}_darwin_amd64.tar.gz"
      sha256 "bd587a2348baba454dc8e49eb34d24fbf9ece9224539b27739405616881eb9dd"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/haoyinag/gkit/releases/download/v#{version}/gkit_#{version}_linux_arm64.tar.gz"
      sha256 "c6e78ab6725032d4214503eec477a619be6dfe9438d176e12a04f5ece8d374ab"
    end
    on_intel do
      url "https://github.com/haoyinag/gkit/releases/download/v#{version}/gkit_#{version}_linux_amd64.tar.gz"
      sha256 "d2b890295836cf6b9f0050182e8f1b4ec9de8700590705abdce4b43045750076"
    end
  end

  def install
    bin.install "gkit"
  end

  def caveats
    <<~EOS
      To enable shell completions, `gk`, camelCase wrappers (`gNew`, `gMerge`, ...), and optional `g`:
        gkit setup --with-g
      Then restart your terminal.
    EOS
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/gkit version")
  end
end
