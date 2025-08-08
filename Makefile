BINARY_NAME=media-processor
OUTPUT_DIR=build
OUTPUT_FILE=$(OUTPUT_DIR)/$(BINARY_NAME)

build:
	GOOS=linux GOARCH=amd64 go build -o $(OUTPUT_FILE) ./cmd/server/main.go

push-binary:
	git add $(OUTPUT_FILE)
	git commit -m "build: update binary"
	git push

deploy: build push-binary