# syntax=docker/dockerfile:1

# ---- build ----
# Base images are pinned by digest; Renovate keeps tag and digest current.
FROM golang:1.25-alpine@sha256:1ae0735f00daffa3aaf1363a5184c0d2dc55c78e3db4ec70241cdac97bf84b59 AS build
WORKDIR /src

# Cache module downloads separately from the source.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# Static, stripped binary so it runs on the distroless static base below.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/packing-api .

# ---- runtime ----
# distroless static: no shell, no package manager, just the binary + CA certs.
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/packing-api /packing-api
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/packing-api"]
