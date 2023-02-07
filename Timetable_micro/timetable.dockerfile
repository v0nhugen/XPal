# syntax=docker/dockerfile:1
FROM golang:1.19-alpine

WORKDIR /app


COPY go.mod ./
COPY go.sum ./

COPY . /app/
RUN go get github.com/go-sql-driver/mysql 
RUN go get github.com/gorilla/mux
RUN go get github.com/joho/godotenv
RUN go mod download
RUN go mod tidy

COPY *.go ./


RUN go build -o /xpal-timetable-micro


EXPOSE 1000

CMD [ "/xpal-timetable-micro" ]

