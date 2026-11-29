# Apartman Alma 713 website – Umbrel / Docker image.
# Copies the prebuilt static program (the website is compiled into it),
# so the image builds on the Umbrel itself without internet.
FROM scratch
ARG TARGETARCH=amd64
COPY bin/alma713-weboldal-linux-${TARGETARCH} /weboldal
ENV PORT=8080 TZ=Europe/Budapest
EXPOSE 8080
USER 1000:1000
ENTRYPOINT ["/weboldal"]
