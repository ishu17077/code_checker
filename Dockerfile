FROM golang:1.25.4-alpine3.22 AS golang
WORKDIR /app

COPY ./go.mod .
COPY ./go.sum .

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o ./main .

FROM alpine:3.22.2

WORKDIR /root/

RUN apk add curl build-base openjdk17 python3 py3-pip

#? Sanity Checks
RUN java -version
RUN gcc --version
RUN python --version
RUN g++ --version

COPY --from=golang /app/main .

EXPOSE 3000

RUN chmod +x ./main

CMD [ "./main" ]
