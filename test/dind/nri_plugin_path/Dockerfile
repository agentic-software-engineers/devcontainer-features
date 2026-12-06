# A dev container with an NRI plugin in a folder of its own, one that ends at once
FROM ubuntu:26.04@sha256:d66b366dac61b575bee2aef07e9c26e8070096fbe84a3d4d3eb0da069b5d76db
RUN mkdir -p /opt/example/nri \
  && printf '#!/bin/sh\nexit 0\n' > /opt/example/nri/10-probe \
  && chmod 0755 /opt/example/nri/10-probe
