# Hub – Umbrel / Docker image. Copies the prebuilt static program (the page is compiled into it),
# so the image builds on the Umbrel itself without internet.
FROM scratch
ARG TARGETARCH=amd64
COPY bin/hub-linux-${TARGETARCH} /hub
ENV DATA_DIR=/data PORT=8080 AGENT_PORT=8082 TZ=Europe/Budapest
EXPOSE 8080 8082
USER 1000:1000
ENTRYPOINT ["/hub"]
