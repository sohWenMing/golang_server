# take the golang image
FROM golang:1.26.1-bookworm AS builder
# move into the app folder, within the image
WORKDIR /app
# copy go.mod and go.sum the root, remember that the context of the build is the root of the project
COPY go.mod go.sum ./
# get all the dependencies
RUN go mod download
# copy everything from the context, into the working folder, /app
COPY . .
# build the binary 
RUN go build -o /bin/server ./cmd/app/main.go

# now make another image, take it from the builder
FROM debian:bookworm-slim
COPY --from=builder /bin/server /server
CMD ["/server"]
