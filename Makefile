run-dev: build-dev
	./simple-discord-rpc.exe

build-dev:
	go build .

build:
	go build -ldflags -H=windowsgui .
