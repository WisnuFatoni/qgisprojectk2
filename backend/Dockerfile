# Pake versi Golang terbaru yang cocok sama laptopmu
FROM golang:alpine

WORKDIR /app

# Copy kodingan kamu ke dalem Docker
COPY . .

# Download library (Fiber, JWT, dll)
RUN go mod download

# Trik Rahasia: Install alat pembaca perubahan (Air) dari repo terbarunya
RUN go install github.com/air-verse/air@latest

EXPOSE 8080

# Kito ganti dari 'go run main.go' jadi langsung manggil 'air'
CMD ["air"]