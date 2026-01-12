# How - AI Shell Assistant

[![Go Version](https://img.shields.io/badge/go-1.22+-blue.svg)](https://golang.org/dl/)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![Build Status](https://img.shields.io/github/actions/workflow/status/Codilas/how/build.yml?branch=main)](https://github.com/Codilas/how/actions)

An intelligent shell assistant that helps you with commands, explanations, and code generation directly from your terminal. Powered by AI, aware of your context, and integrated with your shell environment.

## Table of Contents

- [About](#about)
- [Features](#features)
- [Requirements](#requirements)
- [Installation](#installation)
- [Configuration](#configuration)
- [Usage Examples](#usage-examples)
- [Architecture](#architecture)
- [Supported AI Providers](#supported-ai-providers)
- [Development](#development)
- [Contributing](#contributing)
- [Troubleshooting](#troubleshooting)
- [License](#license)

## About

`how` is a command-line tool that brings the power of AI-assisted development directly to your terminal. Whether you need help with shell commands, want code examples in various languages, or need explanations of complex concepts, `how` understands your current context and provides intelligent, actionable responses.

**Motivation**: As developers, we spend a significant amount of time in the terminal researching commands, writing scripts, and solving problems. `how` eliminates the context switching to web browsers and documentation by providing instant, AI-powered assistance tailored to your current project and environment.

## Features

- **Context-aware AI assistance** - Understands your current directory, recent commands, git repository status, and environment variables
- **Multiple input methods** - Natural language prompts, command explanations, code generation in multiple languages
- **Multi-provider support** - Extensible provider pattern supporting Claude (Anthropic), GPT-4, and local models
- **Conversation memory** - Remembers context across related questions and maintains conversation history
- **Command integration** - Extracts, suggests, and optionally runs commands directly from AI responses
- **Rich formatting** - Syntax highlighting with language detection, structured output with proper markdown rendering
- **Project awareness** - Detects project type (Python, Node.js, Go, etc.) and provides context-specific assistance
- **Shell integration** - Works seamlessly with bash, zsh, fish, and other shells
- **Interactive setup** - Easy configuration wizard for setting up AI providers and preferences

## Requirements

- **Go 1.22 or higher** - Required to build from source
- **Supported Platforms**:
  - Linux (x86_64, ARM64)
  - macOS (Intel, Apple Silicon)
  - Windows (x86_64)
- **API Key** - At least one AI provider API key (e.g., Anthropic API key for Claude)
- **Internet Connection** - Required for communicating with AI providers

## Installation

### Quick Install (macOS/Linux)

The fastest way to get started:

```bash
curl -sSL https://raw.githubusercontent.com/Codilas/how/main/scripts/install.sh | sh
```

This script will download the latest release for your platform and install it to `~/.local/bin`.

### From Source

If you prefer to build from source:

```bash
git clone https://github.com/Codilas/how.git
cd how
make install
```

The binary will be installed to `~/.local/bin/how`. Add it to your PATH if needed:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

### Platform-Specific Installation

#### Linux

**Using package managers (Debian/Ubuntu):**
```bash
# Add repository and install (if available)
# Currently, manual installation recommended
curl -sSL https://raw.githubusercontent.com/Codilas/how/main/scripts/install.sh | sh
```

**Manual installation:**
```bash
# Download latest release
cd /tmp
wget https://github.com/Codilas/how/releases/download/v<version>/how-linux-amd64
chmod +x how-linux-amd64
sudo mv how-linux-amd64 /usr/local/bin/how
```

#### macOS

**Using Homebrew (if formula available):**
```bash
brew install Codilas/how/how
```

**Manual installation:**
```bash
# For Apple Silicon (M1/M2/M3):
curl -sSL https://raw.githubusercontent.com/Codilas/how/main/scripts/install.sh | sh

# Or manually:
cd /tmp
wget https://github.com/Codilas/how/releases/download/v<version>/how-darwin-arm64
chmod +x how-darwin-arm64
sudo mv how-darwin-arm64 /usr/local/bin/how
```

**For Intel Macs:**
```bash
cd /tmp
wget https://github.com/Codilas/how/releases/download/v<version>/how-darwin-amd64
chmod +x how-darwin-amd64
sudo mv how-darwin-amd64 /usr/local/bin/how
```

#### Windows

**Using PowerShell:**
```powershell
# Download and run installer script (if available)
# Or manually download from releases:
# https://github.com/Codilas/how/releases/download/v<version>/how-windows-amd64.exe

# Add to PATH or place in System32
Move-Item .\how-windows-amd64.exe "C:\Program Files\how.exe"
```

### System-wide Installation

To install for all users on the system:

```bash
make install-system  # Requires sudo
```

## Configuration

### Initial Setup

Configure `how` with your AI provider credentials:

```bash
how setup
```

This interactive wizard will:
1. Ask you to choose an AI provider (e.g., Anthropic/Claude)
2. Prompt you to enter your API key
3. Configure default settings
4. Optionally set up shell integration

### Configuration Directory

Configuration is stored in `~/.config/how/` with the following structure:

```
~/.config/how/
├── config.yaml          # Main configuration file
└── history.json         # Conversation history (if enabled)
```

### Configuration File Structure

The `config.yaml` file contains:

```yaml
# Which provider to use by default
currentProvider: anthropic

# Provider configurations
providers:
  anthropic:
    type: anthropic
    apiKey: sk-ant-...
    model: claude-3-5-sonnet-20241022
    maxTokens: 4096
    temperature: 0.7
    topP: 1.0

# Context gathering settings
context:
  includeFiles: true        # Include local files in context
  includeHistory: 10        # Number of recent shell commands to include
  includeEnvironment: false # Include environment variables
  includeGit: true          # Include git status and branch info
  maxContextSize: 8000      # Maximum context tokens
  excludePatterns:          # Patterns to exclude from context
    - "*.log"
    - "node_modules"
    - ".git"

# Display/formatting options
display:
  syntaxHighlight: true     # Enable syntax highlighting
  showContext: false        # Show context info in output
  emoji: true               # Use emoji in output
  color: true               # Use colored output

# Conversation history settings
history:
  enabled: true             # Enable history
  maxSize: 100              # Maximum history entries
  filePath: ~/.config/how/history.json
```

### Environment Variable Overrides

Any configuration can be overridden with environment variables prefixed with `HOW_`:

```bash
# Override API key
export HOW_PROVIDERS_ANTHROPIC_APIKEY="your-key-here"

# Override model
export HOW_PROVIDERS_ANTHROPIC_MODEL="claude-3-opus-20240229"

# Override current provider
export HOW_CURRENTPROVIDER="anthropic"
```

## Usage Examples

### Basic Queries

```bash
# Ask questions
how explain kubernetes pods
how what is the difference between TCP and UDP
how what are the best practices for API design

# Get explanations
how explain OAuth 2.0
how describe the CAP theorem
```

### Code Generation

```bash
# Generate code snippets
how write a bash script to backup MySQL
how create a Python function to parse JSON
how write a Go function to fetch and parse HTTP responses
how create a React component for user authentication

# Get specific language examples
how write a JavaScript function to validate email addresses
how create a SQL query to find duplicate records
how write a Ruby script to parse CSV files
```

### Command Help

```bash
# Get command suggestions
how find files larger than 1GB
how recursively search for text in files
how check system disk usage
how list all open network connections
how kill a process by name
how compress a directory recursively
```

### Project-Aware Assistance

```bash
# Understands your project context
cd my-python-project/
how how do I add type hints to this project?
how what's a good structure for unit tests?

cd my-node-project/
how best way to handle async errors?
how how do I optimize webpack build size?
```

### Using Flags

```bash
# Stream responses for longer outputs
how --stream explain machine learning algorithms

# Use specific provider
how --provider anthropic "how do I use async/await in Python?"

# Verbose mode (shows context and metadata)
how --verbose "explain REST APIs"

# Custom configuration file
how --config /path/to/config.yaml "your question here"
```

### Available Commands

```bash
# Configure AI provider
how setup

# View conversation history
how history

# List configured providers
how providers

# Install shell integration
how install

# Show version
how --version

# Get help
how --help
```

## Architecture

### Project Structure

```
how/
├── cmd/
│   └── how/
│       └── main.go          # Entry point
├── internal/
│   ├── cli/                 # Command-line interface
│   │   ├── root.go         # Root command and prompt handler
│   │   ├── setup.go        # Setup wizard
│   │   ├── history.go      # History management
│   │   ├── providers.go    # Provider listing
│   │   └── install.go      # Shell integration
│   ├── config/              # Configuration management
│   │   └── config.go       # Config loading and saving
│   ├── context/             # Context gathering
│   │   ├── context.go      # Main context gathering
│   │   ├── git.go          # Git information
│   │   ├── history.go      # Command history
│   │   └── project.go      # Project detection
│   └── manager/             # Provider management
│       ├── manager.go      # Manager implementation
│       └── factory.go      # Provider factory pattern
├── pkg/
│   ├── providers/           # Provider interfaces and implementations
│   │   ├── interface.go    # Provider interface
│   │   ├── types.go        # Common types
│   │   ├── utils.go        # Utility functions
│   │   ├── errors.go       # Error types
│   │   └── anthropic/      # Anthropic/Claude provider
│   │       ├── provider.go
│   │       └── templates.go
│   ├── extractor/           # Response parsing
│   │   └── command.go      # Command extraction from responses
│   ├── text/                # Text formatting
│   │   └── formatter.go    # Markdown and syntax highlighting
│   └── version/             # Version information
│       └── version.go      # Version constants
└── ...
```

### Provider Pattern

The project uses the **Provider Pattern** for extensibility:

1. **Provider Interface** (`pkg/providers/interface.go`) - Defines the contract all providers must implement:
   - `SendPrompt(prompt string, ctx *Context) (*Response, error)`
   - `SendPromptStream(prompt string, ctx *Context) (chan ResponseChunk, error)`
   - `GetInfo() ProviderInfo`

2. **Provider Manager** (`internal/manager/manager.go`) - Registers and manages provider instances:
   - Factory pattern for creating providers
   - Provider lookup and lifecycle management
   - Configuration-driven instantiation

3. **Implementations** (`pkg/providers/anthropic/`) - Concrete implementations for specific services:
   - Anthropic/Claude integration
   - Request/response handling
   - API-specific logic (templates, error handling)

This architecture allows easy addition of new providers (OpenAI, Ollama, etc.) without modifying core code.

### Context Awareness

The context gathering system (`internal/context/`) collects information about:
- **Git**: Current branch, repository, and status
- **Shell History**: Recent executed commands
- **Project Structure**: Files, dependencies, project type
- **Environment**: Current directory and environment variables

This context is passed to AI providers to generate more accurate and relevant responses.

### Build Variables

The application is built with version information injected at build time:
- `Version` - Git tag or commit hash
- `GitCommit` - Short commit hash
- `BuildDate` - Build timestamp

## Supported AI Providers

### Anthropic Claude

**Status**: ✅ Fully Supported

`how` includes first-class support for Anthropic's Claude models:

```bash
# During setup, select Anthropic and provide your API key
how setup

# Use Claude for all queries
how "your question here"
```

**Supported Models**:
- `claude-3-5-sonnet-20241022` (Recommended - best balance of speed and quality)
- `claude-3-opus-20240229` (Most capable, slower)
- `claude-3-haiku-20240307` (Fastest, less capable)

**Features**:
- Streaming responses for real-time output
- Custom system prompts
- Token counting and cost tracking
- Vision capabilities (images in context)

### Adding New Providers

To add support for a new provider (e.g., OpenAI, Ollama):

1. Create a new directory: `pkg/providers/yourprovider/`
2. Implement the `Provider` interface
3. Register in the factory: `internal/manager/factory.go`
4. Add configuration validation in `internal/cli/setup.go`

Example structure:

```go
// pkg/providers/openai/provider.go
package openai

import "github.com/Codilas/how/pkg/providers"

type Provider struct {
    // Your provider-specific fields
}

func (p *Provider) SendPrompt(prompt string, ctx *providers.Context) (*providers.Response, error) {
    // Implementation
}

// ... other required methods
```

## Development

### Requirements

- Go 1.22 or higher
- `golangci-lint` (for linting)
- `git` (for version information)

### Setup Development Environment

```bash
# Clone the repository
git clone https://github.com/Codilas/how.git
cd how

# Setup development environment (installs dependencies and tools)
make setup-dev
```

### Available Make Commands

| Command | Description |
|---------|-------------|
| `make build` | Build the binary to `bin/how` |
| `make install` | Build and install to `~/.local/bin/how` |
| `make install-system` | Build and install system-wide to `/usr/local/bin/how` (requires sudo) |
| `make dev` | Build with race detection enabled (for development) |
| `make test` | Run all tests |
| `make test-race` | Run tests with race detection |
| `make lint` | Run linter (golangci-lint) |
| `make fmt` | Format all Go code |
| `make deps` | Tidy and download Go modules |
| `make clean` | Remove build artifacts |
| `make release` | Build release binaries for all platforms |
| `make setup-dev` | Setup development environment |

### Building

```bash
# Development build
make dev

# Production build
make build

# Run the binary
./bin/how "your prompt here"
```

### Testing

```bash
# Run all tests
make test

# Run with race detection (recommended for concurrency issues)
make test-race

# Run specific package tests
go test -v ./internal/config
```

### Code Quality

```bash
# Format code
make fmt

# Lint code
make lint

# View linter report
golangci-lint run --verbose
```

### Release Process

```bash
# Build release binaries for all platforms
make release

# Binaries will be created in ./releases/
# - how-linux-amd64
# - how-darwin-amd64 (Intel macOS)
# - how-darwin-arm64 (Apple Silicon)
# - how-windows-amd64.exe

# Use goreleaser for full release pipeline
goreleaser release --rm-dist
```

## Contributing

We welcome contributions! Whether you're fixing bugs, adding features, or improving documentation, your help is appreciated.

### Getting Started

1. Fork the repository on GitHub
2. Clone your fork: `git clone https://github.com/yourusername/how.git`
3. Create a feature branch: `git checkout -b feature/your-feature`
4. Make your changes and commit: `git commit -am 'Add new feature'`
5. Push to your fork: `git push origin feature/your-feature`
6. Submit a Pull Request to the main repository

### Development Guidelines

- **Code Style**: Follow Go conventions and existing code style
- **Testing**: Write tests for new features (`*_test.go` files)
- **Commits**: Use clear, descriptive commit messages
- **Documentation**: Update README and inline comments as needed
- **Linting**: Run `make lint` before submitting PR
- **Testing**: Run `make test` to ensure all tests pass

### Areas for Contribution

- **New Providers**: Add support for additional AI services (OpenAI, Ollama, local models)
- **Features**: Conversation history improvements, better context detection, shell aliases
- **Documentation**: Improve guides, add examples, translate to other languages
- **Bug Fixes**: Report and fix issues on the GitHub issue tracker
- **Performance**: Optimize context gathering and response formatting

### Code Standards

- Use clear variable and function names
- Add comments for complex logic
- Follow Go best practices (error handling, interface design)
- Prefer composition over inheritance
- Keep functions focused and testable

For detailed guidelines, see [CONTRIBUTING.md](.github/CONTRIBUTING.md)

## Troubleshooting

### Issues and Solutions

#### API Key Issues

**Problem**: "Failed to authenticate with provider"

**Solutions**:
1. Verify your API key is correct: `how setup`
2. Check environment variable if using override: `echo $HOW_PROVIDERS_ANTHROPIC_APIKEY`
3. Ensure your API key has the correct permissions in the provider's dashboard
4. Check if your API key has reached rate limits or quota

#### Command Not Found

**Problem**: `command not found: how`

**Solutions**:
1. Verify installation: `which how`
2. Check `~/.local/bin` is in your PATH: `echo $PATH`
3. Add to PATH if missing: `export PATH="$HOME/.local/bin:$PATH"`
4. Add to shell profile for persistence:
   ```bash
   echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
   ```

#### Configuration Issues

**Problem**: "Failed to load config" or settings not being applied

**Solutions**:
1. Reset to defaults: `rm -rf ~/.config/how/`
2. Run setup wizard: `how setup`
3. Check config file syntax: `cat ~/.config/how/config.yaml`
4. Use custom config path: `how --config /path/to/config.yaml "prompt"`
5. Enable verbose mode to see errors: `how --verbose "prompt"`

#### Connection Issues

**Problem**: Timeout or connection refused errors

**Solutions**:
1. Check internet connection: `ping google.com`
2. Verify API endpoint is reachable
3. Check firewall/proxy settings
4. Try with streaming disabled: `how "prompt"` (vs `how --stream "prompt"`)
5. Increase timeout (if supported): Check config for timeout settings

#### Performance Issues

**Problem**: Slow responses or high memory usage

**Solutions**:
1. Reduce context size in config: `maxContextSize: 4000`
2. Limit history inclusion: `includeHistory: 5`
3. Use faster model: Change to `claude-3-haiku` in config
4. Disable file inclusion: `includeFiles: false`

### Getting Help

- **GitHub Issues**: Report bugs at https://github.com/Codilas/how/issues
- **Discussions**: Ask questions at https://github.com/Codilas/how/discussions
- **Documentation**: Check existing docs and examples
- **Verbose Mode**: Use `how --verbose "prompt"` to see detailed debugging info

### FAQ

**Q: What information does `how` collect?**
A: Local context only - working directory, recent shell history, git info. No data is sent to our servers, only to your configured AI provider.

**Q: Is my API key safe?**
A: Your API key is stored locally in `~/.config/how/config.yaml` and only sent to your configured AI provider. We never see your keys.

**Q: Can I use multiple providers?**
A: Yes! Configure multiple providers in `how setup` and switch with `how --provider providername "prompt"`

**Q: Does `how` work offline?**
A: No, it requires internet connectivity to communicate with AI providers.

**Q: Can I use local models?**
A: Yes, with Ollama or similar services. You'll need to add a provider integration (contributions welcome!).

**Q: How much do queries cost?**
A: Costs depend on your provider and model. Check your provider's pricing page. Claude pricing info: https://www.anthropic.com/pricing/claude

## License

This project is licensed under the MIT License - see [LICENSE](LICENSE) file for details.

---

Made with ❤️ by [Codilas](https://github.com/Codilas)
