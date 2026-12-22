#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

TOKEN="$(cat real_server/token)"

# The client trusts the server through the token and enrolls its own certificate with it.
check "remote added with a trust token" incus remote add ci "$TOKEN"

# The server accepts the client certificate, so requests run as a trusted TLS client.
check "server trusts the client" bash -c "incus info ci: | grep -qx 'auth: trusted'"
check "client authenticates over TLS" bash -c "incus info ci: | grep -qE '^ *auth_user_method: tls$'"

# The trusted client reads the server's instances.
check "instances listed on the server" incus list ci:

# Report the results
reportResults
