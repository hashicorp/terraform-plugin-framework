# Generate copywrite headers
.PHONY: generate
generate:
	cd tools; go generate ./...

# Run this if working on the website locally to run in watch mode.
.PHONY: website
website:
	$(MAKE) -C website website

# Use this if you have run `website/build-local` to use the locally built image.
.PHONY: website/local
website/local:
	$(MAKE) -C website website/local

# Run this to generate a new local Docker image.
# Use a local Docker image if you want to verify that images embedded in pages render correctly.
.PHONY: website/build-local
website/build-local:
	$(MAKE) -C website website/build-local

.PHONY: lint
lint:
	golangci-lint run

.PHONY: fmt
fmt:
	gofmt -s -w -e .

.PHONY: test
test:
	go test -v -cover -timeout=120s -parallel=4 ./...
