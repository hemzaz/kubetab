.PHONY: build install clean test fmt vet check mod

BINARY_NAME=kubetab
INSTALL_PATH=$(HOME)/.local/bin

build:
	go build -o $(BINARY_NAME) .

install: build
	mkdir -p $(INSTALL_PATH)
	cp $(BINARY_NAME) $(INSTALL_PATH)/
	chmod +x $(INSTALL_PATH)/$(BINARY_NAME)
	@echo "Installed to $(INSTALL_PATH)/$(BINARY_NAME)"
	@echo ""
	@echo "Add this to your ~/.zshrc:"
	@echo "  [[ -o interactive && -n \"\$$ITERM_SESSION_ID\" ]] && eval \"\$$(kubetab init --shell zsh --preserve ns)\""
	@echo "  alias kc='kubecm --config \"\$$KUBECONFIG\"'"

clean:
	rm -f $(BINARY_NAME)
	go clean

test:
	go test -v ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

check: fmt vet test
	@echo "All checks passed!"

mod:
	go mod download
	go mod tidy

