# go build -o app
FROM alpine
# https://hub.docker.com/_/alpine
# A minimal Docker image based on Alpine Linux with a complete package index and only 5 MB in size!
# update my type use ghosty terminal so good >_<

WORKDIR /app/
ADD ./app /app/

ENTRYPOINT ["./app"]
