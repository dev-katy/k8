KIND_CONFIG ?= kind/kind-config.yaml
KUBE_CONTEXT ?= kind-kind-mysql
CLUSTER_NAME ?= kind-mysql

.PHONY: create
create: create-cluster apply-k8s-files

.PHONY: create-cluster
create-cluster:
	@echo "Creating a Kubernetes cluster with Kind"
	kind create cluster -v 3 --name $(CLUSTER_NAME) --config $(KIND_CONFIG)

.PHONY: apply-k8s-files
apply-k8s-files:
	kubectl --context $(KUBE_CONTEXT) apply --namespace default -k k8s

.PHONY: k8s-exec-mysql
k8s-exec-mysql:
	kubectl --context $(KUBE_CONTEXT) run `whoami`-mysql-client --image=mariadb:10.5 -it --rm --restart=Never -- mysql -u user -ppassword -h maria-10-5.default.svc.cluster.local --port 3306 database

.PHONY: k8s-port-forward-mysql
k8s-port-forward-mysql:
	kubectl --context $(KUBE_CONTEXT) -n default port-forward service/maria-10-5 --address 0.0.0.0 --address :: 3306:3307

.PHONY: delete-cluster
delete-cluster:
	kind delete cluster --name $(CLUSTER_NAME)

.PHONY: delete
delete: delete-cluster
