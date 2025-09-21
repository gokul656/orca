default: run-test

run-test:
	go test -timeout 30s -run ^TestJsonPath$ github.com/gokul656/orca/test

proto-gen:
	protoc --go_out=. --go-grpc_out=. internal/proto/task.proto

# Directly connect with service discovery