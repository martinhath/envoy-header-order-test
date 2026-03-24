FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod main.go .
RUN go mod tidy && CGO_ENABLED=0 go build -o /extauthz .

FROM alpine:3.20
COPY --from=build /extauthz /extauthz
EXPOSE 9000
ENTRYPOINT ["/extauthz"]
