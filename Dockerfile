FROM node:22-bookworm-slim AS frontend
WORKDIR /build
COPY frontend/package*.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

FROM golang:1.26-alpine AS backend
WORKDIR /build
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /calculator ./cmd/server

FROM scratch
COPY --from=backend /calculator /calculator
COPY --from=frontend /build/dist /web
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/calculator","-static","/web"]
