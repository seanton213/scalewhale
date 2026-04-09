FROM golang:1.22-alpine AS builder

WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /scalewhale .

FROM scratch

COPY --from=builder /scalewhale /scalewhale

EXPOSE 8080

ENTRYPOINT ["/scalewhale"]
