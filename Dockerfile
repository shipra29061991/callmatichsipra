# -------------------------------
# 1️⃣ Build Vite frontend
# -------------------------------
FROM node:20-alpine AS frontend

WORKDIR /app/web

COPY cm-app/package*.json ./
RUN npm ci

COPY cm-app/ .
RUN npm run build


# -------------------------------
# 2️⃣ Build Go backend
# -------------------------------
FROM golang:1.25-bookworm AS backend

WORKDIR /app/server

COPY cm-api/go.mod cm-api/go.sum ./
RUN go mod download

COPY cm-api/ .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o app




# -------------------------------
# 3️⃣ Final runtime image
# -------------------------------
FROM debian:bookworm-slim

WORKDIR /app

# Copy backend and frontend
COPY --from=backend /app/server/app /app/app
COPY --from=frontend /app/web/dist /app/cm-app/dist

# Install dependencies needed for aws CLI
RUN apt-get update && apt-get install -y \
    curl \
    unzip \
    && rm -rf /var/lib/apt/lists/*

# Download AWS CLI v2
RUN curl "https://awscli.amazonaws.com/awscli-exe-linux-x86_64.zip" -o "awscliv2.zip" \
    && unzip awscliv2.zip \
    && ./aws/install -i /aws-cli -b /usr/local/bin \
    && rm -rf awscliv2.zip aws
EXPOSE 8080
ENV PORT=8080

CMD ["/app/app"]
