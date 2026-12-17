ARG BUILDER_IMAGE=harness0.harness.io/oci/docker_artifacts/hhi/go:1.26.12
ARG RUNTIME_IMAGE=harness0.harness.io/oci/docker_artifacts/hhi/harnessos-alpine:1

# ----- Builder image
FROM ${BUILDER_IMAGE} AS builder

ARG FIPS_MODE=disabled
ARG COMMIT_SHA

WORKDIR /splitd
COPY . .

RUN set -e; export GITHUB_SHA="${COMMIT_SHA}"; \
  if [ "${FIPS_MODE}" = "enabled" ]; then \
    echo "building in fips mode"; \
    make clean splitd-fips; \
    mv splitd-fips splitd; \
  else \
    echo "building in standard mode"; \
    make clean splitd; \
  fi

# ----- Alpine runner for standard and FIPS images
FROM ${RUNTIME_IMAGE} AS runner

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /splitd/splitd /opt/splitd/splitd

RUN mkdir -p /var/run/splitd && chown 65532:65532 /var/run/splitd

ENV SPLITD_CONTAINER=true
USER 65532:65532
EXPOSE 8887
ENTRYPOINT ["/opt/splitd/splitd"]
