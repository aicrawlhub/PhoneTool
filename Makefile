all:
	go build -ldflags="-s -w" -o dist/phonetool main.go
