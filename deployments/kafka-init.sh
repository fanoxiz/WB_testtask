#!/usr/bin/env bash

set -euo pipefail

BROKER="${KAFKA_BROKER:-kafka:9092}"
TOPIC="${KAFKA_TOPIC:-search.events}"
PARTITIONS="${KAFKA_PARTITIONS:-3}"
REPLICATION="${KAFKA_REPLICATION:-1}"
KAFKA_BIN="${KAFKA_BIN:-/opt/kafka/bin}"

printf "Waiting for Kafka at %s...\n" "$BROKER"
for i in {1..30}; do
  if "$KAFKA_BIN/kafka-topics.sh" --bootstrap-server "$BROKER" --list > /dev/null 2>&1; then
    break
  fi
  sleep 2
  if [ "$i" -eq 30 ]; then
    echo "Kafka did not become ready in time(("
    exit 1
  fi
done

"$KAFKA_BIN/kafka-topics.sh" \
  --bootstrap-server "$BROKER" \
  --create \
  --if-not-exists \
  --topic "$TOPIC" \
  --replication-factor "$REPLICATION" \
  --partitions "$PARTITIONS"

printf "Topic %s is ready\n" "$TOPIC"
