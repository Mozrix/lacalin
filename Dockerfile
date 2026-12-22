# --- Stage 1: Build Frontend (Vite + React + Inertia) ---
FROM node:20-alpine AS frontend
WORKDIR /app

COPY package.json package-lock.json* ./
RUN npm ci

COPY resources ./resources
COPY public ./public
COPY vite.config.* tsconfig.json* tailwind.config.* postcss.config.* ./

RUN npm run build


# --- Stage 2: Build Backend (Goravel Go Binary) ---
FROM golang:1.23-alpine AS backend
WORKDIR /app

RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o main .


# --- Stage 3: Minimal Production Runtime ---
FROM alpine:3.20 AS runtime
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Jakarta

# Salin binary Goravel
COPY --from=backend /app/main ./main

# Salin aset frontend hasil build & file statis publik
COPY --from=frontend /app/public ./public

# Salin template root Inertia (jika ada) & migrasi database
COPY --from=backend /app/resources/views ./resources/views
COPY --from=backend /app/database ./database

# Port default Goravel (sesuaikan dengan env APP_PORT di hosting)
EXPOSE 3000

CMD ["./main"]