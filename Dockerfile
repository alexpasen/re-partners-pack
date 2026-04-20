FROM golang:1.26-alpine AS deps

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

FROM deps AS build

ARG TARGET=local

COPY . .

RUN if [ "$TARGET" = "lambda" ]; then \
        CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
        go build -ldflags="-s -w" -o /out/bootstrap ./cmd/server; \
    else \
        CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/server ./cmd/server; \
    fi

FROM alpine:3.21 AS local

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=build /out/server ./server

EXPOSE 8080

ENV APP_ENV=local \
    PORT=8080

ENTRYPOINT ["./server"]

FROM public.ecr.aws/lambda/provided:al2023 AS lambda

COPY --from=build /out/bootstrap /var/task/bootstrap

CMD ["bootstrap"]

FROM scratch AS export
COPY --from=build /out/bootstrap ./bootstrap
