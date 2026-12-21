# Use the extracted, verified Linux amd64 release as the entire build context.
FROM scratch
ARG VERSION
ARG SOURCE_REVISION
LABEL org.opencontainers.image.title="Storm CLI" \
      org.opencontainers.image.source="https://github.com/Storm-Harbor/storm-harbor-control-plane" \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${SOURCE_REVISION}"

COPY --chmod=0555 storm /usr/local/bin/storm
COPY --chmod=0444 LICENSE build-info.txt build-manifest.json /usr/share/doc/storm/
COPY --chmod=0444 licenses/go-LICENSE.txt licenses/recovery-contracts-LICENSE.txt licenses/recovery-contracts-NOTICE.txt licenses/yaml-v4-LICENSE.txt licenses/yaml-v4-NOTICE.txt /usr/share/doc/storm/licenses/

USER 65532:65532
ENTRYPOINT ["/usr/local/bin/storm"]
