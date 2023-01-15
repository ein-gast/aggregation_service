# 
FROM golang:1.18.9-bullseye AS build

WORKDIR /app

ADD go.mod go.sum /app/
RUN go mod download && go mod verify

COPY . /app
RUN CGO_ENABLED=0 go build -v -o /usr/local/bin/aggregation_service ./cmd/aggregation_service

# 
FROM golang:1.18.9-bullseye AS user
ENV USER=serviceuser
ENV UID=10001

RUN adduser \    
    --disabled-password \    
    --gecos "" \    
    --home "/nonexistent" \    
    --shell "/sbin/nologin" \    
    --no-create-home \    
    --uid "${UID}" \    
    "${USER}"
# 
FROM scratch
COPY --from=build /usr/local/bin/aggregation_service /aggregation_service
COPY --from=user /etc/passwd /etc/passwd
COPY --from=user /etc/group /etc/group
USER serviceuser:serviceuser
ENTRYPOINT [ "/aggregation_service" ]
