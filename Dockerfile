# Build stage. CGO is off so the binary is static and can run on a
# distroless base with no libc.
FROM golang:1.25-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/magic-cube ./cmd/server

# Runtime stage. Distroless carries no shell or package manager, so there is
# very little in the image beyond the binary itself.
FROM gcr.io/distroless/static-nonroot

COPY --from=build /out/magic-cube /magic-cube

EXPOSE 3000
USER nonroot:nonroot

ENTRYPOINT ["/magic-cube"]
