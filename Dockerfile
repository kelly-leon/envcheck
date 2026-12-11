FROM golang:1.22-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /envcheck .

FROM alpine:3.20
COPY --from=build /envcheck /usr/local/bin/envcheck
ENTRYPOINT ["envcheck"]
