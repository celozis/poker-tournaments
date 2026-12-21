FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY config ./config
COPY internal ./internal
ARG TARGET
RUN CGO_ENABLED=0 go build -o /app ./cmd/${TARGET}

FROM scratch
COPY --from=build /app /app
USER 10001:10001
ENTRYPOINT ["/app"]