#!/usr/bin/env bats

export SYSTEM_NAME="$(uname -s | tr '[:upper:]' '[:lower:]')"
export PROCFILE_BIN="build/$SYSTEM_NAME/procfile-util-amd64"

setup_file() {
  make prebuild $PROCFILE_BIN
}

teardown_file() {
  make clean
}

@test "[lax] comments" {
  run $PROCFILE_BIN check -P fixtures/comments.Procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "valid procfile detected 2custom, cron, custom, release, web, wor-ker"

  run $PROCFILE_BIN list -P fixtures/comments.Procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "2custom
cron
custom
release
web
wor-ker"

  run $PROCFILE_BIN show -P fixtures/comments.Procfile -p web
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "node web.js"
}

@test "[lax] forwardslash-comments" {
  run $PROCFILE_BIN check -P fixtures/forwardslash-comments.Procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "valid procfile detected web, worker, worker-2"

  run $PROCFILE_BIN show -P fixtures/forwardslash-comments.Procfile -p worker
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "node worker.js"

  run $PROCFILE_BIN list -P fixtures/forwardslash-comments.Procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "web
worker
worker-2"
}

@test "[lax] multiple" {
  run $PROCFILE_BIN check -P fixtures/multiple.Procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "valid procfile detected release, web, webpacker, worker"

  run $PROCFILE_BIN list -P fixtures/multiple.Procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "release
web
webpacker
worker"
}

@test "[lax] port" {
  run $PROCFILE_BIN check -P fixtures/port.Procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "valid procfile detected web, worker"

  run $PROCFILE_BIN show -P fixtures/port.Procfile -p web
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "node web.js --port 5000"

  run $PROCFILE_BIN list -P fixtures/port.Procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "web
worker"
}

@test "[strict] comments" {
  run $PROCFILE_BIN check -S -P fixtures/comments.Procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "valid procfile detected 2custom, cron, custom, release, web, wor-ker"

  run $PROCFILE_BIN list -S -P fixtures/comments.Procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "2custom
cron
custom
release
web
wor-ker"
}

@test "[strict] forwardslash-comments" {
  run $PROCFILE_BIN check -S -P fixtures/forwardslash-comments.Procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "valid procfile detected web, worker, worker-2"

  run $PROCFILE_BIN show -S -P fixtures/forwardslash-comments.Procfile -p worker
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "node worker.js"

  run $PROCFILE_BIN list -S -P fixtures/forwardslash-comments.Procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "web
worker
worker-2"
}

@test "[strict] multiple" {
  run $PROCFILE_BIN check -S -P fixtures/multiple.Procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "valid procfile detected release, web, webpacker, worker"

  run $PROCFILE_BIN list -S -P fixtures/multiple.Procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "release
web
webpacker
worker"
}

@test "[strict] port" {
  run $PROCFILE_BIN check -S -P fixtures/port.Procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "valid procfile detected web, worker"

  run $PROCFILE_BIN show -S -P fixtures/port.Procfile -p web
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "node web.js --port 5000"

  run $PROCFILE_BIN list -S -P fixtures/port.Procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  assert_output "web
worker"
}

@test "[cli] version" {
  run $PROCFILE_BIN version
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  [[ -n "$output" ]]

  run $PROCFILE_BIN --version
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  [[ -n "$output" ]]
}

@test "[cli] help" {
  run $PROCFILE_BIN --help
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  for cmd in check delete exists expand export list set show version; do
    [[ "$output" == *"  $cmd "* ]]
  done

  run $PROCFILE_BIN help show
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  [[ "$output" == *"-d, --default-port"* ]]
}

@test "[cli] commands keep their flags" {
  local global="-P, --procfile|-D, --delimiter|-d, --default-port|-S, --strict|--no-color|-q, --quiet"
  local -A flags=(
    [check]=""
    [list]=""
    [exists]="-p, --process-type"
    [delete]="-p, --process-type|-s, --stdout|-w, --write-path"
    [set]="-p, --process-type|-c, --command|-s, --stdout|-w, --write-path"
    [show]="-a, --allow-getenv|-e, --env-file|-p, --process-type"
    [expand]="-a, --allow-getenv|-e, --env-file|-p, --process-type"
    [export]="--app|--description|-e, --env-file|--format|--formation|--group|--home|--limit-coredump|--limit-cputime|--limit-data|--limit-file-size|--limit-locked-memory|--limit-open-files|--limit-user-processes|--limit-physical-memory|--limit-stack-size|--location|--log-path|--nice|--prestart|--working-directory-path|--run|--timeout|--user"
  )

  for cmd in "${!flags[@]}"; do
    run $PROCFILE_BIN $cmd --help
    echo "command: $cmd"
    echo "output: $output"
    echo "status: $status"
    [[ "$status" -eq 0 ]]
    [[ "$output" != *"-d, --debug"* ]]
    IFS='|' read -ra expected <<<"$global${flags[$cmd]:+|${flags[$cmd]}}"
    for flag in "${expected[@]}"; do
      echo "flag: $flag"
      [[ "$output" == *"$flag "* ]]
    done
  done
}

@test "[cli] commands accept existing flags" {
  local global="-P tmp/nonexistent.Procfile -D : -d 3000 -S"
  local -a invocations=(
    "check $global"
    "list $global"
    "exists $global -p web"
    "delete $global -p web -s -w tmp/nonexistent"
    "set $global -p web -c x -s -w tmp/nonexistent"
    "show $global -a -e tmp/nonexistent.env -p web"
    "expand $global -a -e tmp/nonexistent.env -p web"
    "export $global --app a --description d -e tmp/nonexistent.env --format systemd --formation all=1 --group g --home /h --limit-coredump 1 --limit-cputime 1 --limit-data 1 --limit-file-size 1 --limit-locked-memory 1 --limit-open-files 1 --limit-user-processes 1 --limit-physical-memory 1 --limit-stack-size 1 --location tmp/nonexistent --log-path /l --nice 1 --prestart p --working-directory-path / --run /r --timeout 5 --user u"
  )

  for invocation in "${invocations[@]}"; do
    run $PROCFILE_BIN $invocation </dev/null
    echo "invocation: $invocation"
    echo "output: $output"
    echo "status: $status"
    [[ "$status" -eq 1 ]]
    [[ "$output" == *"no entries found in Procfile"* ]]
  done
}

@test "[cli] -d sets the default port" {
  for flag in "-d 3000" "-d3000" "-d=3000" "-Sd 3000" "--default-port 3000"; do
    run $PROCFILE_BIN show -P fixtures/port.Procfile -p web $flag
    echo "flag: $flag"
    echo "output: $output"
    echo "status: $status"
    [[ "$status" -eq 0 ]]
    assert_output "node web.js --port 3000"
  done

  run $PROCFILE_BIN show -P tmp/nonexistent.Procfile -d 3000 </dev/null
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
  [[ "$output" != *"(from flag)"* ]]
}

@test "[cli] flag values that look like flags are kept" {
  run $PROCFILE_BIN set --stdout -P fixtures/port.Procfile -p web -c "-dfoo"
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  [[ "$output" != *"(from flag)"* ]]
  assert_output "web: -dfoo
worker: node worker.js"
}

@test "[cli] --debug enables debug output" {
  run $PROCFILE_BIN show -P tmp/nonexistent.Procfile --debug </dev/null
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
  [[ "$output" == *"--debug=true (from flag)"* ]]
}

@test "[cli] usage errors" {
  run $PROCFILE_BIN show --nonexistent-flag
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 2 ]]
  [[ "$output" == *"unknown flag"* ]]

  run $PROCFILE_BIN
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 2 ]]
  [[ "$output" == *"USAGE"* ]]
}

@test "[cli] export --quiet hides progress" {
  local location
  location="$(mktemp -d)"

  run $PROCFILE_BIN export -P fixtures/export.Procfile --format systemd --location "$location"
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  [[ "$output" == *"writing: "* ]]

  run $PROCFILE_BIN export -P fixtures/export.Procfile --format systemd --location "$location" --quiet
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  [[ "$output" != *"writing: "* ]]
  rm -rf "$location"
}

@test "[cli] FORCE_COLOR colors output" {
  FORCE_COLOR=1 run $PROCFILE_BIN show -P tmp/nonexistent.Procfile </dev/null
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
  [[ "$output" == *$'\e['* ]]
}

@test "[cli] --no-color disables colors" {
  FORCE_COLOR=1 run $PROCFILE_BIN show -P tmp/nonexistent.Procfile --no-color </dev/null
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
  [[ "$output" != *$'\e['* ]]

  FORCE_COLOR=1 run $PROCFILE_BIN --no-color show -P tmp/nonexistent.Procfile </dev/null
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
  [[ "$output" != *$'\e['* ]]

  FORCE_COLOR=1 NO_COLOR=1 run $PROCFILE_BIN show -P tmp/nonexistent.Procfile </dev/null
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
  [[ "$output" != *$'\e['* ]]
}

flunk() {
  {
    if [[ "$#" -eq 0 ]]; then
      cat -
    else
      echo "$*"
    fi
  }
  return 1
}

assert_equal() {
  if [[ "$1" != "$2" ]]; then
    {
      echo "expected: $1"
      echo "actual:   $2"
    } | flunk
  fi
}

assert_exit_status() {
  exit_status="$1"
  if [[ "$status" -ne "$exit_status" ]]; then
    {
      echo "expected exit status: $exit_status"
      echo "actual exit status:   $status"
    } | flunk
    flunk
  fi
}

assert_failure() {
  if [[ "$status" -eq 0 ]]; then
    flunk "expected failed exit status"
  elif [[ "$#" -gt 0 ]]; then
    assert_output "$1"
  fi
}

assert_success() {
  if [[ "$status" -ne 0 ]]; then
    flunk "command failed with exit status $status"
  elif [[ "$#" -gt 0 ]]; then
    assert_output "$1"
  fi
}

assert_output() {
  local expected
  if [[ $# -eq 0 ]]; then
    expected="$(cat -)"
  else
    expected="$1"
  fi
  assert_equal "$expected" "$output"
}

assert_output_contains() {
  local input="$output"
  local expected="$1"
  local count="${2:-1}"
  local found=0
  until [ "${input/$expected/}" = "$input" ]; do
    input="${input/$expected/}"
    found=$((found + 1))
  done
  assert_equal "$count" "$found"
}

assert_output_not_exists() {
  [[ -z "$output" ]] || flunk "expected no output, found some"
}
