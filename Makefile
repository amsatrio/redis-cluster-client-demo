
.SILENT: run

APP_NAME=redis-cluster-client-demo

start:
	go run main.go
build:
	go build -o bin/${APP_NAME}
build_win64:
	GOOS=windows GOARCH=amd64 go build -o bin/${APP_NAME}.exe
build_win32:
	GOOS=windows GOARCH=386 go build -o bin/${APP_NAME}.exe