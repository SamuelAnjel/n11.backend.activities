FROM golang:1.22-alpine as build

WORKDIR /app

COPY . .

RUN GOOS=linux GOARCH=arm64 go build -o app .

FROM arm64v8/alpine:3.20

COPY --from=build /app/app /usr/local/bin/app
EXPOSE 8080
CMD ["app"]