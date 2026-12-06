FROM python:3.12-slim

RUN apt-get update && apt-get install -y \
    git \
    ripgrep \
    tree \
    curl \
    build-essential \
    && rm -rf /var/lib/apt/lists/*

RUN useradd -m -u 1000 sandbox

WORKDIR /workspace

RUN chown sandbox:sandbox /workspace

USER sandbox

CMD ["sleep", "infinity"]