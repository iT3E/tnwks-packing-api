# syntax=docker/dockerfile:1

# ---- build ----
FROM golang:1.25-alpine AS build
WORKDIR /src

# Cache module downloads separately from the source.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# Static, stripped binary so it runs on the distroless static base below.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/packing-api .

# ---- runtime ----
# distroless static: no shell, no package manager, just the binary + CA certs.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/packing-api /packing-api
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/packing-api"]
