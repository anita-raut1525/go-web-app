FROM golang:1.22.5 as base 

WORKDIR /app

# Dependencies for go application are store in go.mod file

COPY go.mod .

#Download Dependencies 

RUN go mod download 
 #Copy code from source (local) to destination 

COPY . .

RUN go build -o main .

# Final stage 

FROM gcr.io/distroless/base

COPY --from=base /app/main .

COPY --from=base /app/static ./static

EXPOSE 8080

CMD ["./main"]