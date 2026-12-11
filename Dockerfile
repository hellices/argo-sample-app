FROM mcr.microsoft.com/oss/go/microsoft/golang:1.24 AS build
ARG VERSION=dev
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=${VERSION}" -o /app .

FROM mcr.microsoft.com/azurelinux/distroless/minimal:3.0
COPY --from=build /app /app
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/app"]
