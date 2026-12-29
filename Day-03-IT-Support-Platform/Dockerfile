FROM golang:1.28-rc-alpine AS builder
WORKDIR /app
COPY app/go.mod ./
COPY app/main.go ./
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-w -s" -o /out/server .

FROM scratch
COPY --from=builder /out/server /server
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/server"]
