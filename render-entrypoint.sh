#!/bin/sh
set -eu

: "${DATABASE_URL:?DATABASE_URL is required}"
: "${PAYMENT_DATABASE_URL:?PAYMENT_DATABASE_URL is required}"
: "${REDIS_URL:?REDIS_URL is required}"

# Both processes share the container network namespace. Keep gRPC private.
export PAYMENT_GRPC_ADDR=127.0.0.1:50051
export PAYMENT_SIMULATOR_ADDR=127.0.0.1:50051

app_pid=
sim_pid=

stop_children() {
    trap '' TERM INT
    if [ -n "$app_pid" ]; then
        kill -TERM "$app_pid" 2>/dev/null || true
        wait "$app_pid" 2>/dev/null || true
    fi
    if [ -n "$sim_pid" ]; then
        kill -TERM "$sim_pid" 2>/dev/null || true
        wait "$sim_pid" 2>/dev/null || true
    fi
}

trap 'stop_children; exit 0' TERM INT

/app/payment-simulator &
sim_pid=$!

attempt=0
until nc -z -w 1 127.0.0.1 50051 2>/dev/null; do
    if ! kill -0 "$sim_pid" 2>/dev/null; then
        wait "$sim_pid" || true
        echo 'Payment Simulator exited before gRPC was ready' >&2
        exit 1
    fi
    attempt=$((attempt + 1))
    if [ "$attempt" -ge 60 ]; then
        echo 'Payment Simulator gRPC startup timed out' >&2
        stop_children
        exit 1
    fi
    sleep 1
done

echo 'Payment Simulator gRPC is ready' >&2
/app/ticketflow &
app_pid=$!

while kill -0 "$app_pid" 2>/dev/null && kill -0 "$sim_pid" 2>/dev/null; do
    sleep 1
done

if ! kill -0 "$app_pid" 2>/dev/null; then
    if wait "$app_pid"; then
        exit_status=1
    else
        exit_status=$?
    fi
else
    if wait "$sim_pid"; then
        exit_status=1
    else
        exit_status=$?
    fi
fi

echo 'An application process exited; stopping the container' >&2
stop_children
exit "$exit_status"
