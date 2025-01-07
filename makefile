BINARY_NAME=jenkins-job-trigger

all: build

build:
	GOARCH=amd64 GOOS=linux go build -o ${BINARY_NAME} -mod vendor main.go

clean:
	rm ${BINARY_NAME}
