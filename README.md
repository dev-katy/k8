# Movie Problem

Schema stored in ./k8s/schemas/movies_actors.sql

## Directory Structure

Directory     | Purpose
--------------|-------------------
./cmd         | Golang code
./k8s         | Kubernetes file
./k8s/schemas | SQL schemas to start in Kubernetes
./kind        | Configuration for Kind Kubernetes cluster

## Dependencies

- make
- kubectl
- kind

## Make

`make create`

Start Kubernetes cluster with kind, start MariaDB instance with schema

`make apply-k8s-files`

Apply files in `./k8s` to the Kind kubernetes cluster

`make k8s-exec-mysql`

Start a pod with MariaDB which contains a `mysql` command to connect to the in-cluster MySQL