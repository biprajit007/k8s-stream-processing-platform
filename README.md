# k8s-stream-processing-platform

## Overview
An educational event-streaming project with a Go producer, Python consumer, optional Kafka, and an NGINX-compatible gateway story for Kubernetes labs.

## Architecture
- Go producer emits JSON events
- Python consumer aggregates event values
- Optional Kafka can sit between producers and consumers
- NGINX or ingress layer can expose APIs or dashboards

## Components
- `producer/`
- `consumer/`
- `docker-compose.yaml`

## Prerequisites
- Python 3.9+
- Optional Go 1.22+
- Docker optional for Kafka experiments

## Local / Dev Notes
If Go is available:
```bash
cd producer && go run . | python3 ../consumer/consumer.py
```
In this environment Go is unavailable, so the producer is source-first.

## Kubernetes Structure
This repo is designed to be split into producer/consumer Deployments and optional Kafka StatefulSets.

## Configuration
Payload shape is plain JSON with `id`, `value`, and `ts`.

## Implemented vs Conceptual
Implemented: event producer source, consumer, optional Kafka compose file.
Conceptual: exactly-once semantics, schema registry, durable pipeline operations.

## Limitations
- No full K8s manifest pack yet
- No persistent storage

## Safety Notes
Event bursts can overwhelm consumers without backpressure controls.
