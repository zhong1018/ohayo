GOCMD = go
GOBUILD = $(GOCMD) build
BINARY_NAME = ohayo
BIN_DIR := ./build

# 项目名称
PROJECT_NAME := ohayo

#ldflags="-X main.bulidTime=`date +%Y-%m-%d,%H:%M:%S` -X main.gitCommitID=`git rev-parse HEAD`"
ldflags="-X main.bulidTime=`date +%Y-%m-%d,%H:%M:%S`"

# 构建项目
build:
	#GO111MODULE=on CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags ${ldflags} -o ${BIN_DIR}/$(BINARY_NAME) main.go
	cd cmd && rm -f $(BINARY_NAME) && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o $(BINARY_NAME) main.go
	echo "\n编译时间: "$(shell date +'%Y-%m-%d %H:%M:%S')"\n编译分支: "$(shell git rev-parse --abbrev-ref HEAD)
clean:
	${GOCMD} clean
	rm -rf ${BIN_DIR}/*

test:
	${GOCMD} test ./...

.PHONY: build test clean
