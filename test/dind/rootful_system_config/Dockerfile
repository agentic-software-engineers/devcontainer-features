# A dev container whose daemon settings sit both in the system's config dir and in the state dir
FROM ubuntu:26.04@sha256:d66b366dac61b575bee2aef07e9c26e8070096fbe84a3d4d3eb0da069b5d76db
RUN mkdir -p /etc/docker /home/ubuntu/.local/state/dind \
  && echo '{ "labels": ["com.example.source=system"] }' > /etc/docker/daemon.json \
  && echo '{ "labels": ["com.example.source=state"] }' > /home/ubuntu/.local/state/dind/daemon.json \
  && chown -R ubuntu:ubuntu /home/ubuntu/.local
