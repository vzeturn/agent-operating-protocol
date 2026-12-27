# A machine for benchmark runs that holds nothing else. Build it from the root of the repository:
#   docker build -f benchmark/Dockerfile -t aop-benchmark .
# The runner is root; the agent is the user "agent" and cannot read the hidden checks in /root/benchmark.
FROM node:22-bookworm-slim AS node

FROM golang:1.25-bookworm
COPY --from=node /usr/local/bin/node /usr/local/bin/node
COPY --from=node /usr/local/lib/node_modules /usr/local/lib/node_modules
RUN ln -s ../lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm \
 && npm install -g @anthropic-ai/claude-code@2.1.358 \
 && git clone -q --depth 1 --branch v7.1.0 https://github.com/obra/superpowers /opt/superpowers \
 && test "$(git -C /opt/superpowers rev-parse HEAD)" = 522986dabe61efd8bee711a6ffe30df679cf6195 \
 && rm -rf /opt/superpowers/.git \
 && useradd --create-home agent && chmod 700 /root
COPY benchmark /root/benchmark
COPY aop /root/aop
WORKDIR /root/benchmark/runner
RUN go build -o /usr/local/bin/runner .
