# 第一階段: 建置 Go 二進位檔
FROM golang:1.26 AS builder
WORKDIR /app

# 先只複製 go.mod / go.sum，依賴沒變時可以沿用快取
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o native-cloud-hr ./cmd \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o hash-passwords ./cmd/hash-passwords

# 第二階段: 最小化的運行環境（沒有 shell，也沒有 curl）
FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=builder /app/native-cloud-hr /app/hash-passwords ./
EXPOSE 8080
CMD ["./native-cloud-hr"]
