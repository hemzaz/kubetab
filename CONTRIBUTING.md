# Contributing to kubetab

Thank you for your interest in contributing to kubetab! This document provides guidelines and instructions for contributing.

## Development Setup

### Prerequisites

- Go 1.21 or later
- Git
- macOS or Linux (for development)

### Getting Started

1. Fork the repository
2. Clone your fork:
   ```bash
   git clone https://github.com/YOUR_USERNAME/kubetab.git
   cd kubetab
   ```

3. Install dependencies:
   ```bash
   go mod download
   ```

4. Build the project:
   ```bash
   make build
   ```

5. Run tests:
   ```bash
   make test
   ```

## Project Structure

```
kubetab/
├── cmd/                    # CLI commands
│   ├── root.go            # Root command setup
│   ├── init.go            # init command implementation
│   ├── watch.go           # watch command implementation
│   ├── status.go          # status command implementation
│   ├── cleanup.go         # cleanup command implementation
│   └── sysattr_*.go       # Platform-specific code
├── internal/              # Internal packages
│   ├── config/           # Configuration management
│   ├── daemon/           # Daemon/PID file management
│   ├── shell/            # Shell output formatting
│   ├── sync/             # Kubeconfig sync logic
│   └── watcher/          # File watching logic
├── examples/             # Example scripts and configs
├── main.go              # Application entry point
└── Makefile             # Build automation

```

## Making Changes

### Code Style

- Follow standard Go conventions
- Run `go fmt` before committing
- Use meaningful variable and function names
- Add comments for exported functions and types
- Keep functions focused and single-purpose

### Testing

- Add tests for new functionality
- Ensure existing tests pass
- Test on both macOS and Linux if possible
- Test edge cases (missing files, invalid configs, etc.)

### Commit Messages

Follow conventional commit format:

- `feat:` - New feature
- `fix:` - Bug fix
- `docs:` - Documentation changes
- `refactor:` - Code refactoring
- `test:` - Adding or updating tests
- `chore:` - Maintenance tasks

Example:
```
feat: add support for fish shell output format

- Implement fish shell export syntax
- Add tests for fish output
- Update documentation
```

## Pull Request Process

1. Create a feature branch:
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. Make your changes and commit:
   ```bash
   git add .
   git commit -m "feat: your feature description"
   ```

3. Push to your fork:
   ```bash
   git push origin feature/your-feature-name
   ```

4. Create a Pull Request on GitHub

5. Address any review feedback

### PR Guidelines

- Provide a clear description of the changes
- Reference any related issues
- Include tests for new functionality
- Update documentation as needed
- Ensure CI passes (when set up)

## Areas for Contribution

Here are some areas where contributions are particularly welcome:

### Features

- **Windows support** - Add Windows compatibility (WSL, PowerShell)
- **Additional shell support** - Improve fish, bash, other shells
- **Alternative ID sources** - Support for other terminal emulators
- **Config validation** - Enhanced kubeconfig validation and error messages
- **Metrics/telemetry** - Optional metrics for sync operations

### Documentation

- **Tutorials** - Step-by-step guides for common workflows
- **Troubleshooting** - Common issues and solutions
- **Videos** - Screencasts demonstrating features
- **Translations** - Documentation in other languages

### Testing

- **Integration tests** - End-to-end testing
- **Performance tests** - Benchmark sync operations
- **Edge case testing** - Unusual configurations and scenarios

### Bug Fixes

Check the [Issues](https://github.com/eladnoor/kubetab/issues) page for reported bugs.

## Development Tips

### Running Locally

Test your changes without installing:

```bash
# Build
go build -o kubetab .

# Test init command
./kubetab init --print json --watch off

# Test status
./kubetab status

# Test cleanup
./kubetab cleanup --dry-run
```

### Debugging

Enable debug logging:

```bash
./kubetab watch --log-level debug --log /tmp/kubetab-debug.log
tail -f /tmp/kubetab-debug.log
```

### Testing Sync Logic

Create test kubeconfig files:

```bash
# See examples/test-kubetab.sh for a comprehensive test
cd examples
chmod +x test-kubetab.sh
./test-kubetab.sh
```

## Release Process

(For maintainers)

1. Update version in relevant files
2. Update CHANGELOG.md
3. Create and push tag:
   ```bash
   git tag -a v1.0.0 -m "Release v1.0.0"
   git push origin v1.0.0
   ```
4. Create GitHub release with binaries

## Getting Help

- **Documentation** - Check README.md first
- **Issues** - Search existing issues or create a new one
- **Discussions** - Use GitHub Discussions for questions

## Code of Conduct

- Be respectful and inclusive
- Provide constructive feedback
- Focus on the code, not the person
- Help create a welcoming community

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

---

Thank you for contributing to kubetab! 🚀

