FROM node:22-alpine AS ui
WORKDIR /ui
COPY frontend/ .
RUN npm install --no-audit --no-fund && npm run build
FROM golang:1.25-alpine AS api
WORKDIR /go/src/pollroom
COPY backend/ .
RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -o /pollroom .
FROM alpine:3.22
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=api /pollroom .
COPY --from=ui /ui/dist ./web
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/app/pollroom"]
