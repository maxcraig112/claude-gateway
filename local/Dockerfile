FROM debian:bookworm-slim

RUN apt-get update \
 && apt-get install -y --no-install-recommends curl ca-certificates bash \
 && rm -rf /var/lib/apt/lists/* \
 && useradd -m gateway

USER gateway
ARG CLAUDE_VERSION=latest
RUN curl -fsSL https://claude.ai/install.sh | bash -s ${CLAUDE_VERSION}

ENV PATH=/home/gateway/.local/bin:$PATH \
    CLAUDE_CONFIG_DIR=/tmp/.claude
ENTRYPOINT ["claude", "gateway", "--config", "/etc/claude/gateway.yaml"]
