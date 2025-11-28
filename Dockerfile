FROM debian:bookworm-slim

WORKDIR /app

COPY ./bin/redis-cluster-client-demo .
RUN chmod +x redis-cluster-client-demo

CMD ["./redis-cluster-client-demo"]