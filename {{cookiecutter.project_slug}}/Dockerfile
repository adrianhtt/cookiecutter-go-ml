FROM golang:{{ cookiecutter.go_version }}-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/app .

FROM gcr.io/distroless/static-debian12
COPY --from=build /bin/app /app
EXPOSE {{ cookiecutter.port }}
USER nonroot:nonroot
ENTRYPOINT ["/app"]
