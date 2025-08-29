# # Build stage
# FROM golang:1.24.1 AS build
# WORKDIR /app
# COPY go.mod ./
# COPY go.sum ./
# RUN go mod download

# COPY . ./

# # RUN go build -o main . 
# RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
#     go build -trimpath -ldflags="-s -w" -o main .

# # Run stage
# FROM alpine:latest  
# WORKDIR /root/
# COPY --from=build /app/main .
# EXPOSE 8000
# CMD ["./main"]
