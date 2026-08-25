FROM golang:1.26.2
WORKDIR /workspace
ENV GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
RUN go build -mod=vendor -o /usr/local/bin/pulpflow ./cmd/pulpflow
EXPOSE 21229
CMD ["/usr/local/bin/pulpflow"]
