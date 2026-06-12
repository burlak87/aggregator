FROM golang:1.26-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /bin/aggregator ./cmd

FROM alpine:3.22

RUN adduser -D -u 1000 app
USER app

COPY --from=build /bin/aggregator /usr/local/bin/aggregator

EXPOSE 8080

ENTRYPOINT ["aggregator"]
