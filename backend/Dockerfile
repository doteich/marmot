# Stage 1: Build static Go binary (CGO disabled)
FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-w -s" -o /out/marmot-cloud .

# Stage 2: Minimal distroless runtime
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /out/marmot-cloud /marmot-cloud

EXPOSE 3000

HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/marmot-cloud", "-healthcheck"]

ENTRYPOINT ["/marmot-cloud"]
