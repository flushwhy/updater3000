ARG GO_VERSION=1.25.0
FROM golang:${GO_VERSION}-bookworm

ARG GITLEAKS_VERSION=8.24.3

RUN apt-get update \
    && apt-get install -y --no-install-recommends build-essential ca-certificates curl git tar \
    && rm -rf /var/lib/apt/lists/*

RUN set -eux; \
    case "$(dpkg --print-architecture)" in \
        amd64) gitleaks_arch=x64 ;; \
        arm64) gitleaks_arch=arm64 ;; \
        *) echo "Unsupported architecture for the Linux CI image" >&2; exit 1 ;; \
    esac; \
    asset="gitleaks_${GITLEAKS_VERSION}_linux_${gitleaks_arch}.tar.gz"; \
    base="https://github.com/gitleaks/gitleaks/releases/download/v${GITLEAKS_VERSION}"; \
    curl -fsSLO "${base}/${asset}"; \
    curl -fsSLO "${base}/gitleaks_${GITLEAKS_VERSION}_checksums.txt"; \
    grep " ${asset}$" "gitleaks_${GITLEAKS_VERSION}_checksums.txt" | sha256sum -c -; \
    tar -xzf "${asset}" -C /usr/local/bin gitleaks; \
    rm -f "${asset}" "gitleaks_${GITLEAKS_VERSION}_checksums.txt"

RUN GOFLAGS=-p=1 go install golang.org/x/vuln/cmd/govulncheck@v1.2.0

WORKDIR /workspace
