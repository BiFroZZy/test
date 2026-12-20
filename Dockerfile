FROM golang:1.26 AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /buyer-portal ./cmd/app

FROM alpine:3.22
WORKDIR /app
COPY --from=build /buyer-portal /app/buyer-portal
ENV SERVER_PORT=8443
EXPOSE 8443
CMD ["/app/buyer-portal"]
