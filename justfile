set windows-shell := ["pwsh", "-NoLogo", "-NoProfile", "-Command"]

default:
    @just --list

fmt:
    gofmt -w .

fix:
    go fix ./...

vet:
    go vet ./...

test *args:
    go test ./... {{args}}

tidy:
    go mod tidy

# what to run before a commit
check: fmt fix vet test
