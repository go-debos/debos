#!/bin/bash

TEST=0
FAILURES=0
VERBOSE=1

function test_failed {
    local MSG="$1"
    TEST=$(($TEST + 1))
    FAILURES=$(($FAILURES + 1))
    echo "Test ${TEST}: ${MSG}"
}

function test_passed {
    TEST=$(($TEST + 1))
    echo "Test ${TEST}: PASS"
}

function run_cmd {
    local CMD="$@"
    echo
    echo "Running ${CMD}"
    if [[ $VERBOSE == 0 ]]; then
        $CMD &>/dev/null
    else
        $CMD
    fi
    return $?
}

function expect_success {
    local CMD="$@"
    run_cmd $CMD && test_passed || test_failed "${CMD} failed with exitcode $?, expected success"
}

function expect_failure {
    local CMD="$@"
    run_cmd $CMD && test_failed "${CMD} succeeded, failure expected." || test_passed
}

# Check that the unknown properties warning is printed exactly once, even
# though the recipe is parsed on the host and again inside fakemachine.
function expect_warning_once {
    local CMD="$@"
    local OUT
    echo
    echo "Running ${CMD}"
    OUT=$($CMD 2>&1)
    echo "${OUT}"
    local COUNT=$(grep -c "has unknown properties" <<<"${OUT}")
    if [[ $COUNT -eq 1 ]]; then
        test_passed
    else
        test_failed "${CMD} printed the unknown properties warning ${COUNT} times, expected once"
    fi
}

# Check that debos --log=LOG succeeds and that LOG holds the output from the
# host and from running the actions, without naming itself. The arguments are
# not split, so LOG may contain spaces.
function expect_log {
    local LOG="$1"
    shift
    echo
    echo "Running debos --log=${LOG} $*"
    if ! debos --log="${LOG}" "$@"; then
        test_failed "debos --log=${LOG} $* failed, expected success"
    elif ! grep -q "==== run ====" "${LOG}" || ! grep -q "==== Recipe done ====" "${LOG}"; then
        test_failed "${LOG} is missing output"
    elif grep -q "Writing log to" "${LOG}"; then
        test_failed "${LOG} names itself"
    else
        test_passed
    fi
}

function rename_command {
    newname="$1"
    shift
    (exec -a "$newname" "$@")
    return $?
}

if [ -v sudo ]; then
    SUDO=sudo
else
    SUDO=
fi

# Overlay test needs a directory to overlay
mkdir -p A/B/C/D

expect_success debos --help
expect_failure debos --not-a-valid-option
expect_failure debos
expect_failure debos good.yaml good.yaml
expect_failure debos --disable-fakemachine --fakemachine-backend=qemu good.yaml
expect_failure debos missing-file.yaml
expect_failure debos garbled.yaml
expect_failure debos --fakemachine-backend=kvm good.yaml
expect_failure debos verify-fail.yaml
expect_success debos --dry-run good.yaml
expect_failure debos --memory=NotANumber good.yaml
expect_failure debos --scratchsize=NotANumber good.yaml
expect_success debos good.yaml
expect_failure debos bad.yaml
expect_failure debos pre-machine-failure.yaml
expect_failure debos post-machine-failure.yaml
expect_success debos overlay-absolute-path.yaml
expect_failure debos overlay-missing-source.yaml
expect_failure debos overlay-no-source.yaml
expect_success debos overlay-create-destination.yaml
expect_failure debos missing-mountpoint.yaml
expect_failure debos missing-partition.yaml
expect_failure debos run-broken-symlink.yaml
expect_failure debos run-missing-script.yaml
expect_failure debos run-no-exec.yaml
expect_success debos run.yaml
expect_failure debos partition-bad-gpt.yaml
expect_failure rename_command NOT_DEBOS debos good.yaml
expect_success debos unknown-property.yaml
expect_warning_once debos unknown-property.yaml
expect_failure debos --strict unknown-property.yaml
expect_failure debos unknown-property-strict.yaml
expect_success debos unknown-property-recipe.yaml
expect_failure debos --strict unknown-property-recipe.yaml

# fakemachine can't share directories containing spaces at the same path, and
# a symlink's target may be outside the directory holding the symlink
LOGDIR=$(mktemp -d)
mkdir -p "${LOGDIR}/with space" "${LOGDIR}/links" "${LOGDIR}/target" "${LOGDIR}/auto"
ln -s "${LOGDIR}/target/real.log" "${LOGDIR}/links/link.log"
expect_log "${LOGDIR}/plain.log" good.yaml
expect_log "${LOGDIR}/with space/test log.log" good.yaml
expect_log "${LOGDIR}/links/link.log" good.yaml
expect_log "${LOGDIR}/nofakemachine.log" good.yaml --disable-fakemachine
expect_success debos --log --artifactdir="${LOGDIR}/auto" good.yaml
if ls "${LOGDIR}"/auto/debos-*.log >/dev/null 2>&1; then
    test_passed
else
    test_failed "--log without a file name did not create debos-*.log in the artifact directory"
fi
rm -rf "${LOGDIR}"

expect_failure $SUDO debos missing-file.yaml --disable-fakemachine
expect_failure $SUDO debos garbled.yaml --disable-fakemachine
expect_failure $SUDO debos verify-fail.yaml --disable-fakemachine
expect_success $SUDO debos --dry-run good.yaml --disable-fakemachine
expect_success $SUDO debos good.yaml --disable-fakemachine
expect_failure $SUDO debos bad.yaml --disable-fakemachine
expect_failure $SUDO debos pre-machine-failure.yaml --disable-fakemachine
expect_failure $SUDO debos post-machine-failure.yaml --disable-fakemachine
expect_failure $SUDO debos overlay-missing-source.yaml --disable-fakemachine
expect_failure $SUDO debos overlay-no-source.yaml --disable-fakemachine
expect_success $SUDO debos overlay-create-destination.yaml --disable-fakemachine
expect_success $SUDO debos template-uuid5.yaml --disable-fakemachine
expect_failure $SUDO debos template-uuid5-bad-namespace.yaml --disable-fakemachine
expect_success $SUDO debos unknown-property.yaml --disable-fakemachine
expect_failure $SUDO debos --strict unknown-property.yaml --disable-fakemachine
expect_success $SUDO debos unknown-property-recipe.yaml --disable-fakemachine
expect_failure $SUDO debos --strict unknown-property-recipe.yaml --disable-fakemachine

echo
if [[ $FAILURES -ne 0 ]]; then
    SUCCESSES=$(( $TEST - $FAILURES ))
    echo "Error: Only $SUCCESSES/$TEST tests passed"
    exit 1
fi

echo "All tests passed"
