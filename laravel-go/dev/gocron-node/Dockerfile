FROM alpine:3.20

RUN apk add --no-cache bash ca-certificates tzdata

COPY gocron-node /app/gocron-node

WORKDIR /app
EXPOSE 5921

ENTRYPOINT ["/app/gocron-node", "-s", "0.0.0.0:5921", "-allow-root"]
