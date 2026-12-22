# Zala Studio Bemutatók – Umbrel / Docker image.
# Copies the prebuilt static program (the demo sites are compiled into it),
# so the image builds on the Umbrel itself without internet.
FROM scratch
ARG TARGETARCH=amd64
COPY bin/bemutatok-linux-${TARGETARCH} /bemutatok
ENV PORT=8080 TZ=Europe/Budapest
EXPOSE 8080
USER 1000:1000
ENTRYPOINT ["/bemutatok"]
