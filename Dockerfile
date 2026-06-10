# syntax=docker/dockerfile:1

# --- build stage ---
FROM golang:1.25-alpine AS build
WORKDIR /src

# cache deps
COPY go.mod go.sum ./
RUN go mod download

# build static binary (assets baked in via go:embed)
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /conway .

# --- runtime stage ---
FROM scratch
COPY --from=build /conway /conway
EXPOSE 8081
ENTRYPOINT ["/conway"]
