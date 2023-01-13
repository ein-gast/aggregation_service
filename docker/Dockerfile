FROM golang:1.18.9-bullseye AS build

WORKDIR /app

ADD go.mod go.sum /app/
RUN go mod download && go mod verify

COPY . /app
RUN CGO_ENABLED=0 go build -v -o /usr/local/bin/aggregation_service .

FROM scratch

COPY --from=build /usr/local/bin/aggregation_service /aggregation_service
ENTRYPOINT [ "/aggregation_service" ]
