FROM mcr.microsoft.com/devcontainers/go:2.3-1.27

RUN apt-get update \
    && apt-get install -y --no-install-recommends bash-completion curl \
    && rm -rf /var/lib/apt/lists/*

COPY .devcontainer/install-dependencies.sh .devcontainer/.custom-gcl.template.yml /tmp/
RUN bash /tmp/install-dependencies.sh devcontainer \
    && rm /tmp/install-dependencies.sh /tmp/.custom-gcl.template.yml

RUN task --completion bash > "/etc/.task.completion.sh" \
    && echo 'source /etc/.task.completion.sh' >> "/etc/bash.bashrc"
