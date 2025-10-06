FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o pomojka ./

FROM gcr.io/distroless/static:nonroot

WORKDIR /

COPY --from=builder /app/pomojka .

EXPOSE 9090

ENTRYPOINT ["./pomojka"]