default: run-test

run-test:
	go test -timeout 30s -run ^TestJsonPath$ github.com/gokul656/orca/test

# Directly connect with service discovery