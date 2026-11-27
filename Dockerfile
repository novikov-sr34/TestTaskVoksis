FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
COPY resources ./resources
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /fss ./cmd

FROM alpine:3.22
WORKDIR /app
COPY --from=build /fss /app/fss
COPY --from=build /src/web /app/web
COPY --from=build /src/resources /app/resources
EXPOSE 8080
CMD ["/app/fss"]