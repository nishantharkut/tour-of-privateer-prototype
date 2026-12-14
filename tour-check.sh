#!/usr/bin/env bash
# Runs the commands of one tour step in a clean home directory, the way a new user would,
# and fails if the output no longer matches what the step tells the reader to expect.
# Usage: GITHUB_TOKEN=... ./tour-check.sh <owner> <repo>
set -u
owner="${1:?owner}"; repo="${2:?repo}"
: "${GITHUB_TOKEN:?set GITHUB_TOKEN}"
work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
export HOME="$work/home"; mkdir -p "$HOME" && cd "$work" || exit 1
fail=0
check() { # name, condition result (0 = ok), detail
  if [ "$2" -eq 0 ]; then echo "ok    $1"; else echo "FAIL  $1  $3"; fail=1; fi
}

# Step 1: install pvtr (the command the tutorial gives)
/bin/bash -c "$(curl -sSL https://raw.githubusercontent.com/privateerproj/pvtr/main/install.sh)" > install.out 2>&1
check "installer exits 0" $? "$(tail -2 install.out)"
grep -q "Checksum verified" install.out; check "installer verifies the checksum" $? ""
export PATH="$HOME/.privateer/bin:$PATH"
pvtr version > version.out 2>&1
check "pvtr version prints a number" $(grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+' version.out; echo $?) "$(cat version.out)"

# Step 2: install the scanner. Remember what version a new user gets.
pvtr install openssf/github-repo > plugin.out 2>&1
check "plugin install exits 0" $? "$(tail -2 plugin.out)"
grep -q "Successfully installed openssf/github-repo:" plugin.out; check "plugin install reports success" $? ""
plugin_version="$(grep -o 'github-repo:[0-9.]*' plugin.out | head -1 | cut -d: -f2)"
echo "info  plugin version installed: ${plugin_version:-unknown}"
# The tutorial says the version must be later than 0.33.2
printf '%s\n0.33.2\n' "$plugin_version" | sort -V | tail -1 | grep -qx "$plugin_version" && [ "$plugin_version" != "0.33.2" ]
check "plugin is later than 0.33.2" $? "got $plugin_version"

# Step 3 and 4: config and run. Exit code 1 means some controls failed and is normal. Other codes mean the run broke.
mkdir first-run && cd first-run || exit 1
cat > config.yml <<YML
write-directory: results
targets:
  $repo:
    plugin: openssf/github-repo
    vars:
      owner: $owner
      repo: $repo
    policy:
      catalogs:
        - osps-baseline
      applicability:
        - Maturity Level 1
YML
PVTR_VARS_TOKEN="$GITHUB_TOKEN" pvtr run -c config.yml > run.out 2>&1
code=$?
case "$code" in 0|1) check "run finishes (exit $code)" 0 "";; *) check "run finishes" 1 "exit $code: $(tail -2 run.out)";; esac
grep -Eq '[0-9]+ Passed, [0-9]+ Warnings, [0-9]+ Failed, [0-9]+ Possible' run.out; check "summary line has the shape the step shows" $? "$(tail -2 run.out)"
! grep -q "missing required variables" run.out; check "token is read from PVTR_VARS_TOKEN" $? ""

# Step 5: result files
ls "results/$repo" 2>/dev/null | grep -q "\.yaml$"; check "results folder contains a .yaml file" $? "$(ls results 2>&1)"

if [ "$fail" -eq 0 ]; then echo "tour step 1: all checks passed"; else echo "tour step 1: CHECKS FAILED"; exit 1; fi
