# FROM golang:1.17.4-alpine as build

# # Copies your code file from your action repository to the filesystem path `/` of the container
# COPY .  /
# # RUN cd / && go mod download


# RUN ls -lrt /vendor
# RUN cd / && go build -o /jenkins-job-trigger && chmod +x /jenkins-job-trigger

FROM alpine:3.15

COPY jenkins-job-trigger /
COPY entrypoint.sh /entrypoint.sh
# Executes `entrypoint.sh` when the Docker container starts up
ENTRYPOINT ["/entrypoint.sh"]
