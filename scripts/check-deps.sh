#!/usr/bin/env bash
# scripts/check-deps.sh
#
# Checks that required tools are present and meet minimum version requirements.
# Missing tools are installed automatically where possible.

set -euo pipefail

REQUIRED_GO="1.24.5"

# ── helpers ───────────────────────────────────────────────────────────────────

ok()      { printf '  [ok] %s\n' "$*"; }
missing() { printf '  [!!] %s\n' "$*"; }
step()    { printf '\n==> %s\n'  "$*"; }

detect_os() {
    case "$(uname -s 2>/dev/null)" in
        Linux*)           echo "linux"   ;;
        Darwin*)          echo "macos"   ;;
        MINGW*|MSYS*|CYGWIN*) echo "windows" ;;
        *)                echo "unknown" ;;
    esac
}

OS=$(detect_os)

# version_ge <installed> <required>  →  returns 0 if installed >= required
version_ge() {
    local a="$1" b="$2"
    IFS='.' read -r a1 a2 a3 <<< "$a"; a3="${a3:-0}"
    IFS='.' read -r b1 b2 b3 <<< "$b"; b3="${b3:-0}"
    if   (( a1 != b1 )); then (( a1 > b1 ))
    elif (( a2 != b2 )); then (( a2 > b2 ))
    else                      (( a3 >= b3 ))
    fi
}

# ── Go ───────────────────────────────────────────────────────────────────────

# Augment PATH with common Go install locations so we can find it even if the
# user hasn't reopened their shell since installing.
export PATH="$PATH:/usr/local/go/bin:/c/Program Files/Go/bin:/c/usr/local/go/bin"

go_installed() {
    local ver
    if ! command -v go >/dev/null 2>&1; then return 1; fi
    ver=$(go version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+(\.[0-9]+)?' | head -1)
    version_ge "$ver" "$REQUIRED_GO"
}

install_go() {
    missing "Go >= $REQUIRED_GO not found. Attempting automatic installation..."

    case "$OS" in

        windows)
            # winget (Windows 10 1709+ / Windows 11)
            if powershell.exe -NoProfile -Command \
                    "Get-Command winget -ErrorAction SilentlyContinue" \
                    >/dev/null 2>&1; then
                echo "    Using winget..."
                powershell.exe -NoProfile -Command \
                    "winget install GoLang.Go --silent \
                     --accept-source-agreements --accept-package-agreements" \
                && return 0 || true
            fi
            # Chocolatey
            if command -v choco >/dev/null 2>&1; then
                echo "    Using Chocolatey..."
                choco install golang -y && return 0 || true
            fi
            ;;

        macos)
            if command -v brew >/dev/null 2>&1; then
                echo "    Using Homebrew..."
                brew install go && return 0 || true
            fi
            ;;

        linux)
            # snap usually carries the latest upstream Go
            if command -v snap >/dev/null 2>&1; then
                echo "    Using snap..."
                sudo snap install go --classic && return 0 || true
            fi
            if command -v apt-get >/dev/null 2>&1; then
                echo "    Using apt-get..."
                sudo apt-get update -qq
                sudo apt-get install -y golang-go && return 0 || true
            fi
            if command -v dnf >/dev/null 2>&1; then
                echo "    Using dnf..."
                sudo dnf install -y golang && return 0 || true
            fi
            if command -v yum >/dev/null 2>&1; then
                echo "    Using yum..."
                sudo yum install -y golang && return 0 || true
            fi
            if command -v pacman >/dev/null 2>&1; then
                echo "    Using pacman..."
                sudo pacman -S --noconfirm go && return 0 || true
            fi
            ;;
    esac

    # Re-check after install attempt (PATH might have been extended above)
    if go_installed; then return 0; fi

    echo ""
    echo "  Automatic installation failed or the installed version is too old."
    echo "  Please install Go >= $REQUIRED_GO manually from: https://go.dev/dl/"
    echo "  Then open a new terminal and re-run: make diffs"
    exit 1
}

# ── main ─────────────────────────────────────────────────────────────────────

step "Checking dependencies"

if go_installed; then
    ver=$(go version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+(\.[0-9]+)?' | head -1)
    ok "Go $ver"
else
    install_go

    # Re-export PATH once more after a successful install, then re-check.
    export PATH="$PATH:/usr/local/go/bin:/c/Program Files/Go/bin"

    if go_installed; then
        ver=$(go version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+(\.[0-9]+)?' | head -1)
        ok "Go $ver (just installed)"
    else
        echo ""
        echo "  Go was installed but is not yet visible in the current shell."
        echo "  Please open a new terminal and re-run: make diffs"
        exit 1
    fi
fi

echo ""
echo "  All dependencies satisfied."
echo ""
