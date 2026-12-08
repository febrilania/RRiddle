# Hugging Face Space (Docker SDK): builds the game server straight from the
# public GitHub repo, so the Space itself only holds this file and README.md.
# To deploy a newer version: Space → Settings → Factory rebuild.
FROM golang:1.27-alpine AS build
RUN apk add --no-cache git
ARG REPO=https://github.com/febrilania/RRiddle.git
ARG REF=feat/private-room-categories
RUN git clone --depth 1 --branch "$REF" "$REPO" /src
WORKDIR /src/server
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /server
ENV PORT=7860
EXPOSE 7860
ENTRYPOINT ["/server"]
