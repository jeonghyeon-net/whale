#!/usr/bin/env bash
# install-macos.sh — 새 macOS에서 whale을 한 번에 설치합니다.
#
# 수행 순서:
#   1. Xcode Command Line Tools
#   2. Homebrew
#   3. mise, gh
#   4. whale 저장소 준비 (스크립트가 저장소 안에 있으면 그대로 사용, 아니면 클론)
#   5. mise로 Go 1.28rc1 / ripgrep 16.0.0 설치 후 whale 빌드
#   6. ~/.local/bin/whale 설치 및 셸 PATH 설정
#   7. ~/.whale 초기화
#   8. (선택) whale 로그인
#
# 사용법:
#   ./install-macos.sh                 # 저장소가 있으면 그 안에서, 없으면 ~/whale에 클론
#   ./install-macos.sh --dir ~/whale   # 클론/사용할 디렉터리 지정
#   ./install-macos.sh --no-login      # 마지막 로그인 질문 건너뛰기
#   curl -fsSL https://raw.githubusercontent.com/jeonghyeon-net/whale/main/install-macos.sh -o ~/Downloads/install-macos.sh
#   bash ~/Downloads/install-macos.sh
#
# 환경 변수로도 조정할 수 있습니다:
#   WHALE_REPO_URL, WHALE_BRANCH, WHALE_BIN_DIR
#
# macOS 기본 /bin/bash 3.2에서도 동작하도록 작성했습니다.

set -euo pipefail

MARKER_FILE=""
TEMP_FILE=""

if [ -t 1 ]; then
  C_RESET=$'\033[0m'
  C_BLUE=$'\033[1;34m'
  C_GREEN=$'\033[1;32m'
  C_YELLOW=$'\033[1;33m'
  C_RED=$'\033[1;31m'
else
  C_RESET=""
  C_BLUE=""
  C_GREEN=""
  C_YELLOW=""
  C_RED=""
fi

step() { printf '\n%s==> %s%s\n' "$C_BLUE" "$*" "$C_RESET"; }
ok()   { printf '%s✓ %s%s\n' "$C_GREEN" "$*" "$C_RESET"; }
warn() { printf '%s! %s%s\n' "$C_YELLOW" "$*" "$C_RESET" >&2; }
die()  { printf '%s✗ %s%s\n' "$C_RED" "$*" "$C_RESET" >&2; exit 1; }

cleanup() {
  if [ -n "$MARKER_FILE" ]; then
    rm -f "$MARKER_FILE" 2>/dev/null || sudo -n rm -f "$MARKER_FILE" 2>/dev/null || true
    MARKER_FILE=""
  fi
  if [ -n "$TEMP_FILE" ]; then
    rm -f "$TEMP_FILE" 2>/dev/null || true
    TEMP_FILE=""
  fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP
trap 'printf "\n%s✗ 설치 실패 (줄 %s): %s%s\n" "$C_RED" "$LINENO" "$BASH_COMMAND" "$C_RESET" >&2' ERR

has_tty() {
  (exec < /dev/tty) 2>/dev/null
}

run_with_tty() {
  if has_tty; then
    "$@" < /dev/tty
  else
    "$@"
  fi
}

ensure_sudo() {
  if sudo -n true 2>/dev/null; then
    return 0
  fi
  has_tty || die "sudo 비밀번호를 입력할 터미널이 필요해요. Terminal 앱에서 직접 실행해 주세요."
  sudo -v < /dev/tty || die "sudo 인증에 실패했어요."
}

run_sudo() {
  if has_tty; then
    sudo "$@" < /dev/tty
  else
    sudo -n "$@"
  fi
}

abs_path() {
  case "$1" in
    "~") printf '%s\n' "$HOME" ;;
    "~/"*) printf '%s\n' "$HOME/${1#\~/}" ;;
    /*) printf '%s\n' "$1" ;;
    *) printf '%s\n' "$PWD/$1" ;;
  esac
}

validate_path() {
  case "$2" in
    "") die "$1 경로가 비어 있어요." ;;
    *'"'*|*'$'*|*'`'*|*'\'*|*'!'*|*':'*|*$'\n'*|*$'\r'*)
      die "$1에 사용할 수 없는 문자가 들어 있어요: $2"
      ;;
  esac
}

REPO_URL="${WHALE_REPO_URL:-https://github.com/jeonghyeon-net/whale.git}"
BRANCH="${WHALE_BRANCH:-main}"
BIN_DIR="${WHALE_BIN_DIR:-${HOME}/.local/bin}"
WHALE_HOME="${HOME}/.whale"
TARGET_DIR=""
DO_LOGIN=1
ARCH=""
BREW_PREFIX=""
REPO_DIR=""

usage() {
  cat <<'EOF'
Usage: install-macos.sh [options]

macOS에서 Homebrew부터 시작해 whale 설치와 ~/.whale 초기화까지 한 번에 수행합니다.

Options:
  --dir PATH      whale 저장소를 클론하거나 사용할 디렉터리 (기본: 저장소 안이면 그곳, 아니면 ~/whale)
  --no-login      설치 마지막의 whale 로그인 질문을 건너뜀
  -h, --help      이 도움말을 보여줌

Environment:
  WHALE_REPO_URL  클론할 저장소 URL (기본: https://github.com/jeonghyeon-net/whale.git)
  WHALE_BRANCH    클론할 브랜치 (기본: main)
  WHALE_BIN_DIR   whale 바이너리 설치 위치 (기본: ~/.local/bin)
EOF
}

parse_args() {
  while [ "$#" -gt 0 ]; do
    case "$1" in
      --dir)
        [ "$#" -ge 2 ] || die "--dir 뒤에 경로가 필요해요."
        case "$2" in
          "") die "--dir 뒤에 경로가 비어 있어요." ;;
          --*) die "--dir 뒤에 경로가 필요해요." ;;
        esac
        TARGET_DIR="$2"
        shift 2
        ;;
      --dir=*)
        TARGET_DIR="${1#--dir=}"
        [ -n "$TARGET_DIR" ] || die "--dir 뒤에 경로가 비어 있어요."
        shift
        ;;
      --no-login)
        DO_LOGIN=0
        shift
        ;;
      -h|--help)
        usage
        exit 0
        ;;
      *)
        usage >&2
        die "알 수 없는 옵션이에요: $1"
        ;;
    esac
  done
}

normalize_paths() {
  if [ -n "$TARGET_DIR" ]; then
    TARGET_DIR="$(abs_path "$TARGET_DIR")"
  fi
  BIN_DIR="$(abs_path "$BIN_DIR")"
  WHALE_HOME="$(abs_path "$WHALE_HOME")"
  validate_path "WHALE_BIN_DIR" "$BIN_DIR"
}

require_macos() {
  local macos_version=""
  [ "$(uname -s)" = "Darwin" ] || die "이 스크립트는 macOS 전용이에요."
  [ "$(id -u)" -ne 0 ] || die "Homebrew는 root로 설치할 수 없어요. 일반 사용자 계정으로 실행해 주세요."
  ARCH="$(uname -m)"
  case "$ARCH" in
    arm64) BREW_PREFIX="/opt/homebrew" ;;
    x86_64)
      die "최신 Homebrew는 Apple Silicon(arm64)만 지원해요. 이 스크립트는 새 Apple Silicon Mac에서 실행해 주세요."
      ;;
    *) die "지원하지 않는 아키텍처예요: $ARCH" ;;
  esac
  macos_version="$(sw_vers -productVersion)" || die "macOS 버전을 확인하지 못했어요."
  ok "macOS $macos_version / $ARCH 확인"
}

clt_ready() {
  local developer=""
  developer="$(/usr/bin/xcode-select -p 2>/dev/null)" || developer=""
  if [ -z "$developer" ]; then
    return 1
  fi
  if [ -x "$developer/usr/bin/git" ]; then
    return 0
  fi
  return 1
}

try_select_clt() {
  if [ -x /Library/Developer/CommandLineTools/usr/bin/git ]; then
    run_sudo /usr/bin/xcode-select --switch /Library/Developer/CommandLineTools >/dev/null 2>&1 || true
  fi
  return 0
}

ensure_clang_works() {
  local output=""
  if ! /usr/bin/xcrun clang --version >/dev/null 2>&1; then
    output="$(/usr/bin/xcrun clang --version 2>&1)" || true
    case "$output" in
      *license*|*License*)
        die "Xcode 라이선스에 동의해야 해요. 'sudo xcodebuild -license accept'를 실행한 뒤 다시 시도해 주세요."
        ;;
      *)
        die "Command Line Tools 실행에 실패했어요. 'xcode-select --install' 또는 'sudo xcodebuild -license accept'를 실행한 뒤 다시 시도해 주세요."
        ;;
    esac
  fi
}

ensure_clt() {
  local label waited install_rc selected_attempted
  if clt_ready; then
    ensure_clang_works
    ok "Xcode Command Line Tools 이미 설치됨"
    return 0
  fi

  step "Xcode Command Line Tools 설치"
  command -v sudo >/dev/null 2>&1 || die "sudo가 필요해요."
  ensure_sudo

  try_select_clt
  if ! clt_ready; then
    MARKER_FILE="/tmp/.com.apple.dt.CommandLineTools.installondemand.in-progress"
    if ! run_sudo /usr/bin/touch "$MARKER_FILE" 2>/dev/null; then
      touch "$MARKER_FILE" 2>/dev/null || true
    fi

    label="$(
      { /usr/sbin/softwareupdate -l 2>/dev/null || true; } |
        grep -B 1 -E 'Command Line Tools' |
        awk -F'*' '/^ *\*/ { print $2 }' |
        sed -e 's/^ *Label: //' -e 's/^ *//' |
        sort -V |
        tail -n 1 || true
    )"
    if [ -n "$label" ]; then
      printf '  softwareupdate로 설치 중: %s (시간이 걸릴 수 있어요)\n' "$label"
      run_sudo /usr/sbin/softwareupdate -i "$label" --verbose \
        || warn "softwareupdate 설치가 실패했어요. GUI 설치로 다시 시도할게요."
    else
      warn "Command Line Tools 업데이트 목록을 찾지 못했어요. GUI 설치로 시도할게요."
    fi
    if ! rm -f "$MARKER_FILE" 2>/dev/null; then
      run_sudo rm -f "$MARKER_FILE" 2>/dev/null || true
    fi
    MARKER_FILE=""

    try_select_clt
    if ! clt_ready; then
      printf '  설치 창이 뜨면 "설치"를 누르고 완료될 때까지 기다려 주세요...\n'
      install_rc=0
      /usr/bin/xcode-select --install >/dev/null 2>&1 || install_rc=$?
      if [ "$install_rc" -ne 0 ]; then
        try_select_clt
      fi
      if ! clt_ready; then
        if [ "$install_rc" -ne 0 ]; then
          if [ -d /Library/Developer/CommandLineTools ]; then
            warn "xcode-select --install이 종료 코드 ${install_rc}로 끝났지만 설치 디렉터리가 있어요. 설치 완료를 기다릴게요."
          else
            die "xcode-select --install 실행에 실패했어요(종료 코드 $install_rc). 'xcode-select --install'을 직접 실행하거나 GUI 설치 창을 확인해 주세요."
          fi
        fi
        waited=0
        selected_attempted=0
        while ! clt_ready; do
          if [ "$selected_attempted" -eq 0 ] && [ -x /Library/Developer/CommandLineTools/usr/bin/git ]; then
            selected_attempted=1
            try_select_clt
            if clt_ready; then
              break
            fi
          fi
          sleep 5
          waited=$((waited + 5))
          if [ $((waited % 30)) -eq 0 ]; then
            printf '  ... Command Line Tools 설치를 기다리는 중 (%s초, 취소하려면 Ctrl-C)\n' "$waited"
          fi
          if [ "$waited" -ge 900 ]; then
            die "Xcode Command Line Tools 설치를 15분 넘게 기다렸어요. 설치를 마친 뒤 다시 실행해 주세요."
          fi
        done
      fi
    fi
    try_select_clt
  fi

  case "$(/usr/bin/xcode-select -p 2>/dev/null || true)" in
    *Xcode*.app/Contents/Developer)
      if [ -x /usr/bin/xcodebuild ]; then
        run_sudo /usr/bin/xcodebuild -license accept >/dev/null 2>&1 \
          || warn "Xcode 라이선스 동의에 실패했어요. 'sudo xcodebuild -license accept'를 직접 실행해 주세요."
      fi
      ;;
  esac
  clt_ready \
    || die "Xcode Command Line Tools 설치에 실패했어요. 'xcode-select --install'을 직접 실행해 주세요."
  ensure_clang_works
  ok "Xcode Command Line Tools 설치 완료"
}

ensure_homebrew() {
  local shellenv="" brew_version=""
  if [ -x "$BREW_PREFIX/bin/brew" ]; then
    shellenv="$("$BREW_PREFIX/bin/brew" shellenv)" || die "Homebrew 환경을 불러오지 못했어요."
    eval "$shellenv"
    brew_version="$("$BREW_PREFIX/bin/brew" --version | sed -n '1p')" \
      || die "Homebrew 버전을 확인하지 못했어요."
    ok "Homebrew 이미 설치됨: $brew_version"
    return 0
  fi

  if command -v brew >/dev/null 2>&1; then
    BREW_PREFIX="$(brew --prefix)" || die "Homebrew 경로를 확인하지 못했어요."
    shellenv="$("$BREW_PREFIX/bin/brew" shellenv)" || die "Homebrew 환경을 불러오지 못했어요."
    eval "$shellenv"
    brew_version="$("$BREW_PREFIX/bin/brew" --version | sed -n '1p')" \
      || die "Homebrew 버전을 확인하지 못했어요."
    ok "Homebrew 이미 설치됨: $brew_version"
    return 0
  fi

  step "Homebrew 설치"
  command -v curl >/dev/null 2>&1 || die "curl이 필요해요."
  ensure_sudo
  TEMP_FILE="$(mktemp "${TMPDIR:-/tmp}/whale-homebrew-install.XXXXXX")" \
    || die "임시 파일을 만들지 못했어요."
  curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh -o "$TEMP_FILE" \
    || die "Homebrew 설치 스크립트를 다운로드하지 못했어요. 네트워크 연결을 확인해 주세요."
  if has_tty; then
    # Homebrew 설치 스크립트는 비대화형 모드에서 sudo -n을 사용하므로,
    # 새 맥에서는 Terminal과 연결된 대화형 실행으로 비밀번호를 직접 입력받게 합니다.
    printf '  Homebrew 설치가 시작되면 안내에 따라 Enter를 눌러 주세요.\n'
    env -u CI -u NONINTERACTIVE /bin/bash "$TEMP_FILE" < /dev/tty \
      || die "Homebrew 설치에 실패했어요."
  else
    env -u CI -u INTERACTIVE NONINTERACTIVE=1 /bin/bash "$TEMP_FILE" \
      || die "Homebrew 설치에 실패했어요. (비대화형 환경에서는 passwordless sudo가 필요해요.)"
  fi
  rm -f "$TEMP_FILE" 2>/dev/null || true
  TEMP_FILE=""
  [ -x "$BREW_PREFIX/bin/brew" ] || die "Homebrew가 ${BREW_PREFIX}에 설치되지 않았어요."
  shellenv="$("$BREW_PREFIX/bin/brew" shellenv)" || die "Homebrew 환경을 불러오지 못했어요."
  eval "$shellenv"
  brew_version="$("$BREW_PREFIX/bin/brew" --version | sed -n '1p')" \
    || die "Homebrew 버전을 확인하지 못했어요."
  ok "Homebrew 설치 완료: $brew_version"
}

install_tools() {
  step "필요한 도구 설치 (mise, gh)"
  HOMEBREW_NO_AUTO_UPDATE=1 HOMEBREW_NO_INSTALL_CLEANUP=1 \
    "$BREW_PREFIX/bin/brew" install mise gh \
    || die "Homebrew 패키지 설치에 실패했어요."
  export PATH="$BREW_PREFIX/bin:$PATH"
  command -v mise >/dev/null 2>&1 || die "mise 설치를 확인하지 못했어요."
  command -v gh >/dev/null 2>&1 || die "gh 설치를 확인하지 못했어요."
  ok "mise, gh 설치 완료"
}

repo_looks_valid() {
  local dir="$1"
  [ -f "$dir/go.work" ] &&
    [ -f "$dir/mise.toml" ] &&
    [ -d "$dir/cli" ] &&
    [ -d "$dir/agent" ] &&
    [ -f "$dir/cli/go.mod" ] &&
    [ -f "$dir/agent/go.mod" ] &&
    grep -q '^module github\.com/jeonghyeon-net/whale/cli' "$dir/cli/go.mod" 2>/dev/null &&
    grep -q '^module github\.com/jeonghyeon-net/whale/agent' "$dir/agent/go.mod" 2>/dev/null
}

detect_script_repo() {
  local source_dir=""
  if [ -n "${BASH_SOURCE[0]:-}" ] && [ "${BASH_SOURCE[0]}" != "-" ]; then
    source_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" 2>/dev/null && pwd)" || source_dir=""
  fi
  if [ -n "$source_dir" ] && repo_looks_valid "$source_dir"; then
    printf '%s\n' "$source_dir"
    return 0
  fi
  if repo_looks_valid "$PWD"; then
    printf '%s\n' "$PWD"
    return 0
  fi
}

prepare_repo() {
  local detected=""
  if [ -n "$TARGET_DIR" ]; then
    REPO_DIR="$TARGET_DIR"
  else
    detected="$(detect_script_repo)"
    if [ -n "$detected" ]; then
      REPO_DIR="$detected"
    else
      REPO_DIR="${HOME}/whale"
    fi
  fi

  if repo_looks_valid "$REPO_DIR"; then
    ok "whale 저장소 사용: $REPO_DIR"
    return 0
  fi

  if [ -L "$REPO_DIR" ] && [ ! -e "$REPO_DIR" ]; then
    die "${REPO_DIR}는 깨진 심볼릭 링크예요. 실제 저장소 경로를 --dir로 지정해 주세요."
  fi
  if [ -e "$REPO_DIR" ]; then
    [ -d "$REPO_DIR" ] || die "${REPO_DIR}가 디렉터리가 아니에요. 다른 경로를 --dir로 지정해 주세요."
    [ -z "$(ls -A "$REPO_DIR" 2>/dev/null || true)" ] \
      || die "${REPO_DIR}가 비어 있지 않고 whale 저장소도 아니에요. 다른 경로를 --dir로 지정해 주세요."
  fi

  step "whale 저장소 클론 ($REPO_URL)"
  command -v git >/dev/null 2>&1 || die "git이 필요해요."
  mkdir -p "$(dirname "$REPO_DIR")" || die "저장소 상위 폴더를 만들지 못했어요."
  git clone --branch "$BRANCH" "$REPO_URL" "$REPO_DIR" || die "저장소 클론에 실패했어요."
  repo_looks_valid "$REPO_DIR" || die "클론한 디렉터리가 whale 저장소 형태가 아니에요."
  ok "클론 완료: $REPO_DIR"
}

build_whale() {
  local start_dir="$PWD" go_version="" rg_version=""
  cd -- "$REPO_DIR" || die "저장소 디렉터리로 이동하지 못했어요: $REPO_DIR"

  step "mise 도구 설치 (Go 1.28rc1, ripgrep 16.0.0)"
  mise trust "$REPO_DIR/mise.toml" >/dev/null || die "mise 설정을 신뢰하지 못했어요: $REPO_DIR/mise.toml"
  mise install --yes || die "mise install에 실패했어요."
  go_version="$(mise exec -- go version)" || die "Go 실행을 확인하지 못했어요."
  rg_version="$(mise exec -- rg --version | sed -n '1p')" || die "ripgrep 실행을 확인하지 못했어요."
  ok "Go: $go_version"
  ok "ripgrep: $rg_version"

  step "whale 빌드"
  mise exec -- go build -trimpath -ldflags="-s -w" -o "$REPO_DIR/whale" ./cli \
    || die "whale 빌드에 실패했어요."
  ok "빌드 완료: $REPO_DIR/whale"
  cd -- "$start_dir" || die "원래 작업 디렉터리로 돌아가지 못했어요: $start_dir"
}

install_binary() {
  step "whale 바이너리 설치"
  mkdir -p "$BIN_DIR" || die "바이너리 폴더를 만들지 못했어요: $BIN_DIR"
  install -m 0755 "$REPO_DIR/whale" "$BIN_DIR/whale" || die "바이너리 설치에 실패했어요."
  ok "설치 완료: $BIN_DIR/whale"
}

init_whale_home() {
  step "설정 폴더 초기화 (${WHALE_HOME})"
  mkdir -p "$WHALE_HOME" "$WHALE_HOME/memory" "$WHALE_HOME/sessions" "$WHALE_HOME/provider" "$WHALE_HOME/skills" \
    || die "설정 폴더를 만들지 못했어요: $WHALE_HOME"
  chmod 700 "$WHALE_HOME" "$WHALE_HOME/memory" "$WHALE_HOME/sessions" "$WHALE_HOME/provider" "$WHALE_HOME/skills" \
    || die "설정 폴더 권한을 바꾸지 못했어요: $WHALE_HOME"

  if [ ! -e "$WHALE_HOME/mcp.json" ]; then
    printf '{\n  "mcpServers": {}\n}\n' > "$WHALE_HOME/mcp.json" \
      || die "mcp.json을 만들지 못했어요: $WHALE_HOME/mcp.json"
  elif [ ! -f "$WHALE_HOME/mcp.json" ]; then
    die "$WHALE_HOME/mcp.json가 일반 파일이 아니에요. 확인해 주세요."
  fi
  chmod 600 "$WHALE_HOME/mcp.json" || die "mcp.json 권한을 바꾸지 못했어요."
  ok "설정 폴더 준비 완료: $WHALE_HOME"
}

display_path() {
  printf '%s' "${1/#$HOME/~}"
}

write_profile_block() {
  local file="$1"
  local body="$2"
  local start_marker='# >>> whale installer >>>'
  local end_marker='# <<< whale installer <<<'
  local start_count="" end_count="" marker_order="" current_body="" mode="" tmp=""

  touch "$file" || die "$file 파일을 만들지 못했어요."
  start_count="$(grep -Fxc "$start_marker" "$file" 2>/dev/null || true)"
  end_count="$(grep -Fxc "$end_marker" "$file" 2>/dev/null || true)"

  if [ "$start_count" = "0" ] && [ "$end_count" = "0" ]; then
    printf '\n%s\n%s\n%s\n' "$start_marker" "$body" "$end_marker" >> "$file" \
      || die "${file}에 설정을 쓰지 못했어요."
    ok "$(display_path "$file") 설정 추가"
    return 0
  fi

  if [ "$start_count" != "1" ] || [ "$end_count" != "1" ]; then
    die "${file}의 whale installer 마커가 손상되었어요. 해당 파일을 확인해 주세요."
  fi
  marker_order="$(awk -v start="$start_marker" -v end="$end_marker" '
    $0 == start { if (start_line == 0) start_line = NR }
    $0 == end { if (end_line == 0) end_line = NR }
    END { if (start_line > 0 && end_line > 0 && start_line < end_line) print "ok" }
  ' "$file")" || die "${file}의 whale installer 마커를 확인하지 못했어요."
  if [ "$marker_order" != "ok" ]; then
    die "${file}의 whale installer 마커 순서가 올바르지 않아요. 해당 파일을 확인해 주세요."
  fi

  current_body="$(awk -v start="$start_marker" -v end="$end_marker" '
    $0 == start { inside = 1; next }
    $0 == end { inside = 0; next }
    inside { print }
  ' "$file")" || die "${file}의 whale installer 설정을 읽지 못했어요."
  if [ "$current_body" = "$body" ]; then
    ok "$(display_path "$file") 설정 이미 있음"
    return 0
  fi

  mode="$(stat -f '%Lp' "$file" 2>/dev/null || printf '644')"
  tmp="$(mktemp "${TMPDIR:-/tmp}/whale-profile.XXXXXX")" || die "임시 파일을 만들지 못했어요."
  if ! START_MARKER="$start_marker" END_MARKER="$end_marker" BLOCK_BODY="$body" awk '
    $0 == ENVIRON["START_MARKER"] {
      if (!done) {
        print ENVIRON["START_MARKER"]
        print ENVIRON["BLOCK_BODY"]
        print ENVIRON["END_MARKER"]
        done = 1
      }
      skipping = 1
      next
    }
    $0 == ENVIRON["END_MARKER"] {
      skipping = 0
      next
    }
    !skipping { print }
  ' "$file" > "$tmp"; then
    rm -f "$tmp" 2>/dev/null || true
    die "$file 설정을 갱신하지 못했어요."
  fi
  mv -f "$tmp" "$file" || {
    rm -f "$tmp" 2>/dev/null || true
    die "$file 설정을 바꾸지 못했어요."
  }
  chmod "$mode" "$file" 2>/dev/null || true
  ok "$(display_path "$file") 설정 업데이트"
}

setup_shell_profile() {
  step "셸 PATH 설정"
  validate_path "Homebrew 경로" "$BREW_PREFIX"
  local bin_entry="$BIN_DIR"
  if [ "$BIN_DIR" = "$HOME/.local/bin" ]; then
    bin_entry='$HOME/.local/bin'
  fi

  local path_line brew_line env_body zshrc_body bash_body
  if [ "$BIN_DIR" = "$HOME/.local/bin" ]; then
    path_line='case ":$PATH:" in *":$HOME/.local/bin:"*) ;; *) export PATH="$HOME/.local/bin:$PATH" ;; esac'
  else
    printf -v path_line 'case ":$PATH:" in *":%s:"*) ;; *) export PATH="%s:$PATH" ;; esac' "$bin_entry" "$bin_entry"
  fi
  printf -v brew_line 'if [ -z "${HOMEBREW_PREFIX:-}" ] && [ -x "%s/bin/brew" ]; then eval "$("%s/bin/brew" shellenv)"; fi' "$BREW_PREFIX" "$BREW_PREFIX"
  printf -v env_body '%s\n%s' "$brew_line" "$path_line"
  zshrc_body='if command -v mise >/dev/null 2>&1; then eval "$(mise activate zsh)"; fi'
  printf -v bash_body '%s\n%s\n%s' "$brew_line" "$path_line" \
    'if command -v mise >/dev/null 2>&1; then eval "$(mise activate bash)"; fi'

  # .zshenv는 로그인/비로그인 zsh 모두에서 읽히므로 PATH와 Homebrew를 여기에 설정합니다.
  write_profile_block "$HOME/.zshenv" "$env_body"
  write_profile_block "$HOME/.zshrc" "$zshrc_body"
  # 기본 셸이 zsh여도 나중에 bash를 쓸 수 있으므로 bash 프로필도 함께 기록합니다.
  write_profile_block "$HOME/.bash_profile" "$bash_body"
  write_profile_block "$HOME/.bashrc" "$bash_body"
}

verify_install() {
  step "설치 확인"
  [ -x "$BIN_DIR/whale" ] || die "whale 바이너리를 찾을 수 없어요: $BIN_DIR/whale"
  "$BIN_DIR/whale" --help >/dev/null 2>&1 || die "whale 실행에 실패했어요."
  command -v mise >/dev/null 2>&1 || die "mise를 PATH에서 찾을 수 없어요."
  command -v gh >/dev/null 2>&1 || die "gh를 PATH에서 찾을 수 없어요."
  if command -v zsh >/dev/null 2>&1; then
    zsh -n "$HOME/.zshenv" 2>/dev/null || die "$HOME/.zshenv 구문을 확인해 주세요."
    zsh -n "$HOME/.zshrc" 2>/dev/null || die "$HOME/.zshrc 구문을 확인해 주세요."
  fi
  if command -v bash >/dev/null 2>&1; then
    bash -n "$HOME/.bash_profile" 2>/dev/null || die "$HOME/.bash_profile 구문을 확인해 주세요."
    bash -n "$HOME/.bashrc" 2>/dev/null || die "$HOME/.bashrc 구문을 확인해 주세요."
  fi
  ok "whale, mise, gh, 셸 설정 확인 완료"
}

ask_tty() {
  local prompt="$1" default_value="$2" value=""
  if [ -t 0 ]; then
    if ! read -r -p "$prompt" value; then
      printf '__EOF__'
      return 0
    fi
  else
    if ! read -r -p "$prompt" value < /dev/tty; then
      printf '__EOF__'
      return 0
    fi
  fi
  printf '%s' "${value:-$default_value}"
}

maybe_login() {
  if [ "$DO_LOGIN" -eq 0 ]; then
    return 0
  fi
  if [ ! -t 1 ] || { [ ! -t 0 ] && ! has_tty; }; then
    warn "대화형 터미널이 아니라 로그인은 건너뛰어요. 나중에 'whale' 실행 후 /login 또는 'whale login <provider> <account>'로 진행해 주세요."
    return 0
  fi

  printf '\n'
  local answer="" provider="" account=""
  answer="$(ask_tty "지금 whale 로그인을 진행할까요? [Y/n] " "Y")"
  case "$answer" in
    y|Y|yes|YES)
      printf '  provider: openai(브라우저 로그인), ollama(API 키), opencode(API 키)\n'
      provider="$(ask_tty "provider [openai]: " "openai")"
      case "$provider" in
        __EOF__)
          warn "로그인을 건너뛰었어요. 나중에 'whale login <provider> <account>'로 진행해 주세요."
          return 0
          ;;
        openai|ollama|opencode) ;;
        *)
          warn "알 수 없는 provider예요: $provider (지원: openai, ollama, opencode)"
          return 0
          ;;
      esac
      account="$(ask_tty "계정 이름 [main]: " "main")"
      if [ "$account" = "__EOF__" ]; then
        warn "로그인을 건너뛰었어요. 나중에 'whale login <provider> <account>'로 진행해 주세요."
        return 0
      fi
      run_with_tty "$BIN_DIR/whale" login "$provider" "$account" \
        || warn "로그인이 완료되지 않았어요. 나중에 'whale' 실행 후 /login 또는 'whale login $provider $account'로 다시 시도해 주세요."
      ;;
    *)
      ok "로그인은 나중에 'whale' 실행 후 /login 또는 'whale login <provider> <account>'로 진행하면 돼요."
      ;;
  esac
}

main() {
  parse_args "$@"
  normalize_paths
  require_macos
  ensure_clt
  ensure_homebrew
  install_tools
  prepare_repo
  build_whale
  install_binary
  init_whale_home
  setup_shell_profile
  verify_install
  maybe_login

  cat <<EOF

${C_GREEN}whale 설치가 끝났어요!${C_RESET}

  저장소    : $REPO_DIR
  실행 파일 : $BIN_DIR/whale
  설정 폴더 : $WHALE_HOME

새 터미널을 열거나 아래를 실행한 뒤:
  exec ${SHELL:-/bin/zsh} -l

이제 이렇게 사용하면 돼요:
  whale

로그인이 필요하면:
  whale login <openai|ollama|opencode> <account>
  (또는 whale 실행 후 /login)
EOF
}

if [ "${BASH_SOURCE[0]:-$0}" = "$0" ]; then
  main "$@"
fi
