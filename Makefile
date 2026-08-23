.PHONY: proto build run-server run-client docker k8s-deploy k8s-delete

proto:
	protoc --go_out=. --go_opt=module=taskservice \
		--go-grpc_out=. --go-grpc_opt=module=taskservice \
		--proto_path=proto proto/task.proto

build:
	go build ./...

run-server:
	go run ./cmd/server

run-client:
	go run ./cmd/client

docker:
	docker build -t taskservice:local .

k8s-deploy:
	kind load docker-image taskservice:local --name kind
	kubectl apply -f k8s/

k8s-delete:
	kubectl delete -f k8s/
