# The image the rootless_daemon scenario runs on: Ubuntu with a forward proxy for the dev container's loopback.
FROM ubuntu:24.04
RUN apt-get update && apt-get install -y --no-install-recommends tinyproxy && rm -rf /var/lib/apt/lists/*
COPY tinyproxy.conf /etc/tinyproxy/tinyproxy.conf
