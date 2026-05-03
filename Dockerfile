FROM golang:1.25.5

WORKDIR /app

#RUN mkdir ./test

RUN wget http://github.com/golang-migrate/migrate/releases/latest/download/migrate.linux-amd64.deb
RUN dpkg -i migrate.linux-amd64.deb
RUN rm migrate.linux-amd64.deb

RUN apt-get update
RUN apt-get install -y nano
RUN apt-get install -y curl
RUN apt-get install -y iputils-ping
RUN apt-get update

COPY go.mod go.sum ./
COPY . .

ENV GO111MODULE=on
RUN go mod tidy
RUN go mod download

#все эти команды COPY, RUN, все кроме CMD выполняются в образе во время билда
#образ будет содержать в себе все что он в себе скопировал и создал
#CGO_ENABLED=0
RUN GOOS=linux go build -v -o exe_file ./cmd
#CGO_ENABLED 1 делает большим, но не зависимым от других линукс, 0 более легкий
#exe_file все равно исчезнет в dev, потому что репо его сотрет


CMD ["./exe_file"]
#CMD ["go", "run", "./cmd"]


#docker build -t go-image .
#docker run -d -p 5000:3001  --name my go-image
#docker run -d -p 5000:3001 -v ./public/uploads/product:/app/test2 --name my go-image
#docker run -d -p 5000:3001 -v ./public:/app/public --name my go-image
#docker run -d -p 5000:3001 -v .:/app --name my go-image

#docker exec -it my bash

#docker run -it --rm -p 3002:3001 -v ./public:/app/public -w /app --name my go-image-prod bash !!!!!!!!!!
#docker compose build --no-cache --progress=plain   prod