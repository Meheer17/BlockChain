FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN go build -o /bin/node ./cmd/node

FROM alpine:3.19
RUN adduser -D -g '' app
USER app
COPY --from=build /bin/node /bin/node
ENTRYPOINT ["/bin/node"]
