go vet ./... && go build ./... && go test ./... && go mod tidy && go mod verify

go test -coverprofile=final_coverage.out -coverpkg=./... ./... && go tool cover -func=final_coverage.out | findstr "total:"

gofmt -l . | findstr ".go" || echo "All files properly formatted"

findstr /s /c:"// Package" *.go client\\*.go config\\*.go util\\*.go
