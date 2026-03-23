FROM golang:1.24.5-alpine

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY go.mod ./
RUN go mod download

COPY . .

RUN go build -o /usr/local/bin/deploy-cloud-run .

EXPOSE 8080

CMD ["deploy-cloud-run"]
