# Builds the Resonance Riddle game server into a small image.
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /server
# Render (and most hosts) pass the port in $PORT; 8080 is the local default.
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/server"]
