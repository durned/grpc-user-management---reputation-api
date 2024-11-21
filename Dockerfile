FROM golang:1.23.2

# Create a workdir inside the container
WORKDIR /app/3

# Copy the source code into the container
COPY go.mod go.sum ./

COPY ./ ./

# Download dependencies. Dependencies will be cached if the go.mod and go.sum files are not changed
# RUN go mod download

WORKDIR /app/3/cmd

# Build the Go app
RUN CGO_ENABLED=0 GOOS=linux go build -o /my-go-app

WORKDIR /app/3

# Command to run the executable
CMD ["/my-go-app"]
