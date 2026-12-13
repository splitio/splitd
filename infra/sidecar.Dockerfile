ARG FIPS_MODE=disabled

# ----- Builder image
FROM harness0.harness.io/oci/docker_artifacts/hhi/go:1.26.11 AS builder

ARG FIPS_MODE
ARG COMMIT_SHA

WORKDIR /splitd
COPY . .

RUN export GITHUB_SHA="${COMMIT_SHA}"; \
  if [ "${FIPS_MODE}" = "enabled" ]; then \
    echo "building in fips mode"; \
    make clean splitd-fips; \
    mv splitd-fips splitd; \
  else \
    echo "building in standard mode"; \
    CGO_ENABLED=0 make clean splitd; \
  fi

# ----- Standard Alpine runner
FROM harness0.harness.io/oci/docker_artifacts/hhi/harnessos-alpine:1 AS runtime-disabled
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

# ----- Legacy FIPS runner; retained until its crypto build is migrated separately
FROM debian:trixie-slim AS runtime-enabled
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

# ----- Runner image
FROM runtime-${FIPS_MODE} AS runner

COPY --from=builder /splitd/splitd /opt/splitd/splitd

EXPOSE 8887
ENTRYPOINT ["/opt/splitd/splitd"]
