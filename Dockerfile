# The binary is built outside (release workflow and e2e/run.sh:
# CGO_ENABLED=0 go build -trimpath). BIN picks which one: the scaler, or the
# e2e workload app.
# distroless/static:nonroot, pinned by digest.
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
ARG TARGETARCH
ARG BIN=keda-scaler-wait-slo
COPY dist/${BIN}-linux-${TARGETARCH} /app
USER 65532:65532
ENTRYPOINT ["/app"]
