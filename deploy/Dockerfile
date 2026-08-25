FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /out/fix-normalizer ./cmd/server
FROM gcr.io/distroless/static-debian12
COPY --from=build /out/fix-normalizer /fix-normalizer
EXPOSE 8093 9878 9093
ENTRYPOINT ["/fix-normalizer"]
