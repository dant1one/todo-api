# этап 1: сборка в полном образе с компилятором
FROM golang:1.23 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/todo-api . \
 && mkdir -p /out/data

# этап 2: запуск в пустом образе
FROM scratch
COPY --from=build /out/todo-api /todo-api
COPY --from=build --chown=65532:65532 /out/data /data
USER 65532:65532
ENV DATA_FILE=/data/todos.json
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/todo-api", "health"]
ENTRYPOINT ["/todo-api"]
