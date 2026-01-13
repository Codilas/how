# How - AI Shell Assistant

<div align="center">

[![Build Status](https://img.shields.io/github/actions/workflow/status/Codilas/how/release.yml?branch=main&style=flat-square)](https://github.com/Codilas/how/actions/workflows/release.yml)
[![Latest Release](https://img.shields.io/github/v/release/Codilas/how?style=flat-square)](https://github.com/Codilas/how/releases)
[![License](https://img.shields.io/github/license/Codilas/how?style=flat-square)](LICENSE)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Codilas/how?style=flat-square)](go.mod)
[![Go Report Card](https://goreportcard.com/badge/github.com/Codilas/how?style=flat-square)](https://goreportcard.com/report/github.com/Codilas/how)

An intelligent shell assistant that helps you with commands, explanations, and code generation directly from your terminal.

[Features](#-features) • [Installation](#-installation) • [Usage](#-usage) • [Configuration](#-configuration) • [Contributing](#-contributing)

</div>

---

## Table of Contents

- [Demo & Screenshots](#-demo--screenshots)
- [Features](#-features)
- [Installation](#-installation)
- [Quick Start](#quick-start)
- [Usage Examples](#-usage-examples)
- [Configuration](#-configuration)
- [Shell Integration](#-shell-integration)
- [Advanced Configuration](#-advanced-configuration)
- [Troubleshooting & FAQ](#-troubleshooting--faq)
- [Architecture & Development](#-architecture--development)
- [Contributing](#-contributing)
- [Security](#-security)
- [License](#license)

---

## 🎬 Demo & Screenshots

> 📸 Visual demonstrations of How in action coming soon!

```bash
# Quick example - Ask a question
$ how "how do I check disk usage?"
> AI assistant provides detailed explanation and command options

# Generate code
$ how "write a bash script to backup MySQL"
> Complete script generation with explanations

# Context-aware help
$ cd my-project/
$ how "deploy this"
> AI understands your project context and provides specific guidance
```

---

## ✨ Features

- **Context-aware AI assistance** - Understands your current directory, recent commands, git history, and project structure to provide highly relevant help
- **Multiple input methods** - Natural language prompts, command explanations, code generation, and interactive queries
- **Multi-provider support** - Works with Claude (Anthropic), GPT-4, and supports for extensible provider pattern to add new AI services
- **Conversation memory** - Maintains conversation history and context across related questions for coherent multi-turn interactions
- **Command integration** - Intelligently suggests commands, explains what they do, and optionally runs them directly
- **Rich formatting** - Syntax highlighting for code blocks, structured output formatting, and terminal-optimized display
- **Shell integration** - Seamless integration with bash, zsh, and other shells for direct access from your command line
- **Project awareness** - Detects project type (Node.js, Python, Go, etc.) and provides language-specific guidance
- **History management** - Maintains conversation history in `~/.config/how/` for reference and context building
- **Interactive setup** - User-friendly configuration wizard for quick provider setup

---

## 📦 Installation

### Prerequisites

Before installing How, ensure you have:

- **Go 1.22.4 or higher** - [Download Go](https://golang.org/dl/)
- **Git** - For cloning the repository
- **A supported shell** - bash, zsh, or fish
- **Valid AI provider API key** - Claude (Anthropic), GPT-4, or compatible service

Verify your Go installation:

```bash
go version  # Should output Go 1.22.4 or higher
```

### Quick Install (Recommended)

The quickest way to get started:

```bash
curl -sSL https://raw.githubusercontent.com/Codilas/how/main/scripts/install.sh | sh
```

This script will:
- Clone the repository
- Build the binary
- Install to `~/.local/bin/`
- Provide next steps for shell integration

### Install from Source

For more control over the installation:

```bash
# Clone the repository
git clone https://github.com/Codilas/how.git
cd how

# Build and install
make install

# Verify installation
how --version
```

### System-wide Installation

To install to `/usr/local/bin/` (requires sudo):

```bash
make install-system
```

### Verification

After installation, verify everything is working:

```bash
# Check version
how --version

# Run setup wizard
how setup

# Test with a simple query
how "hello"
```

---

## Quick Start

```bash
# 1. Run the setup wizard to configure your AI provider
how setup

# 2. Ask your first question
how "how to find large files?"

# 3. Generate code
how "write a Python function to validate emails"

# 4. Get command explanations
how explain "grep -r 'pattern' ."
```

---

## 🚀 Usage Examples

Usage examples are organized by category to help you find exactly what you need.

### CLI Usage Examples

Basic command-line usage with various input formats:

```bash
# Ask a direct question
how "what is Docker?"

# Ask with natural language markers
how ask "best practices for API design"
how explain "what is containerization?"
how write "a function to parse CSV files in Python"

# Query with multiple words
how "how to optimize database queries"
how "what is difference between let and const in JavaScript"
```

### DevOps & Infrastructure

Examples for DevOps, deployment, and infrastructure tasks:

```bash
# Container management
how "deploy Docker container to Kubernetes"
how "what is the best way to manage secrets in Docker?"
how "create a CI/CD pipeline with GitHub Actions"

# Infrastructure as Code
how "write a Terraform module for AWS EC2"
how "how to set up load balancing with Nginx"

# System administration
how "how to monitor Kubernetes cluster health"
how "write a Bash script to automate backups"
```

### Development & Coding

Examples for software development and coding tasks:

```bash
# Language-specific help
how "write a Go function with error handling"
how "create a REST API endpoint in Node.js"
how "write unit tests in Python using pytest"

# Architecture & Design
how "explain the Factory design pattern"
how "what is Domain-Driven Design and why use it?"

# Debugging & Troubleshooting
how "debug this Go concurrency issue"
how "what causes 'Cannot find module' in Node.js"
how "how to profile Python application for performance"

# Web Development
how "build a React component for user authentication"
how "how to optimize CSS for mobile devices"
```

### Terminal & Shell Integration

Examples for shell commands and terminal operations:

```bash
# File operations
how "find files larger than 1GB"
how "recursively search for text in files"

# Process management
how "check memory usage per process"
how "how to kill a process on specific port"

# Shell scripting
how "write a shell script to process multiple files"
how "how to parse JSON in bash"
```

### Database & Data

Examples for database and data-related queries:

```bash
# SQL & Databases
how "optimize slow SQL queries"
how "write a migration script for PostgreSQL"

# Data Processing
how "process large CSV files efficiently"
how "how to backup and restore MongoDB"
```

### Context-Aware Development

Leverage How's context awareness for project-specific help:

```bash
# Navigate to your project directory
cd my-python-project/

# How understands your project type and provides specific guidance
how "how do I deploy this?"
# Provides Python/Django-specific deployment guidance

how "set up testing for this project"
# Recommends pytest, creates test structure

how "what dependencies do I need?"
# Analyzes project structure and suggests appropriate packages
```

---

## ⚙️ Configuration

### Initial Setup

Run the interactive setup wizard:

```bash
how setup
```

This will guide you through:
1. Selecting your AI provider (Claude, GPT-4, etc.)
2. Entering your API key
3. Choosing default settings
4. Verifying the connection

### Configuration File

Configuration is stored in `~/.config/how/config.yaml`:

```yaml
# Provider settings
provider: "anthropic"           # Options: anthropic, openai
api_key: "your-api-key-here"  # Your provider API key
model: "claude-3-5-sonnet"     # Model name for your provider

# Behavior settings
context_lines: 10              # Recent commands to include for context
max_history: 100               # Maximum conversation history items
auto_run: false                # Auto-run suggested commands (requires confirmation)
color_output: true             # Enable colored output
verbose: false                 # Verbose logging

# Shell integration
shell_integration: true        # Enable shell integration features
```

### Environment Variables

You can also configure How using environment variables:

```bash
# Set API key via environment
export HOW_API_KEY="your-api-key"
export HOW_PROVIDER="anthropic"
export HOW_MODEL="claude-3-5-sonnet"
```

### Provider Setup

#### Anthropic (Claude)

1. Get your API key from [console.anthropic.com](https://console.anthropic.com/)
2. Run `how setup` and select Anthropic
3. Enter your API key when prompted

#### OpenAI (GPT-4)

1. Get your API key from [platform.openai.com](https://platform.openai.com/api-keys)
2. Run `how setup` and select OpenAI
3. Enter your API key when prompted

---

## 🐚 Shell Integration

### Bash Integration

Add to your `~/.bashrc`:

```bash
# How shell integration
export PATH="$PATH:~/.local/bin"
alias h="how"

# Optional: Enhanced history integration
source ~/.config/how/shell/bash_integration.sh
```

### Zsh Integration

Add to your `~/.zshrc`:

```bash
# How shell integration
export PATH="$PATH:~/.local/bin"
alias h="how"

# Optional: Zsh completion
source ~/.config/how/shell/zsh_completion.sh
```

### Fish Integration

Add to your `~/.config/fish/config.fish`:

```fish
# How shell integration
set -gx PATH $PATH ~/.local/bin
alias h="how"
```

### Using as a Command Shortcut

After integration, you can use the shortcut:

```bash
h "docker best practices"
h explain "grep -r"
h write "sort array in Python"
```

---

## 🔧 Advanced Configuration

### Context Management

Configure what context How includes in its prompts:

```bash
# View current context settings
how config show

# Set context lines from history
how config set context_lines 15

# Enable/disable project detection
how config set project_aware true
```

### Custom Providers

How supports a provider pattern for adding custom AI providers. See [Architecture & Development](#-architecture--development) for details.

### History Management

Manage your conversation history:

```bash
# View your conversation history
how history list

# Clear history
how history clear

# Export history
how history export ~/my-conversations.json

# View specific conversation
how history view <conversation-id>
```

### Performance Tuning

For better performance with large projects:

```bash
# Reduce context size for faster responses
how config set context_lines 5

# Disable project detection if not needed
how config set project_aware false

# Use a faster model if available
how config set model "claude-3-haiku"  # Faster but less capable
```

---

## 🆘 Troubleshooting & FAQ

### Installation Issues

**Q: Command 'how' not found after installation**

A: Ensure `~/.local/bin` is in your PATH:

```bash
echo 'export PATH="$PATH:~/.local/bin"' >> ~/.bashrc
source ~/.bashrc
```

**Q: Go 1.22.4+ not installed**

A: Download and install Go from [golang.org/dl/](https://golang.org/dl/)

### API & Configuration Issues

**Q: "Invalid API key" error**

A: 
1. Verify your API key is correct in `~/.config/how/config.yaml`
2. Check that your API key has appropriate permissions
3. Run `how setup` to reconfigure

**Q: API rate limit errors**

A:
1. Wait a few minutes before retrying
2. Reduce `context_lines` to send smaller requests
3. Upgrade your API plan if using a limited tier

**Q: Provider connection fails**

A:
```bash
# Check network connectivity
ping api.anthropic.com

# View detailed error messages
how --verbose query "test"

# Reconfigure provider
how setup
```

### Output & Display Issues

**Q: Colored output looks wrong**

A: Disable color output:

```bash
how config set color_output false
```

**Q: Output is truncated**

A: Use paging:

```bash
how "question" | less
```

### Performance Issues

**Q: Responses are slow**

A:
1. Check network connectivity
2. Reduce context size: `how config set context_lines 5`
3. Use a faster model: `how config set model "claude-3-haiku"`

### FAQ

**How does How access my project context?**

How analyzes your current directory to understand:
- Project type (Node.js, Python, Go, etc.)
- Recently used commands
- Git history and branch information
- File structure and dependencies

**Is my API key secure?**

Yes. API keys are:
- Stored locally in `~/.config/how/config.yaml`
- Never sent anywhere except to your configured provider
- Protected by file system permissions (600)

**Can I use How offline?**

Currently, How requires an internet connection to reach the AI provider. Offline support is on the roadmap.

**How much do API calls cost?**

Costs depend on your provider:
- **Anthropic Claude**: Pay-as-you-go pricing (~$0.003 per 1K input tokens)
- **OpenAI**: Usage-based pricing (varies by model)

Check your provider's pricing page for current rates.

**Can I contribute a new provider?**

Yes! See [Architecture & Development](#-architecture--development) section for the provider interface and guidelines.

---

## 🏗️ Architecture & Development

### Architecture Overview

How uses a modular architecture built around the **Provider Pattern**:

```
cmd/how/main.go                 Entry point - initializes and runs CLI
    ↓
internal/cli                    CLI command handling (root, setup, config)
    ├── root.go                Main command dispatcher
    ├── setup.go               Interactive setup wizard
    └── providers.go           Provider management commands
    ↓
pkg/providers                   Provider abstraction layer
    ├── interface.go            Provider interface definition
    ├── types.go               Shared types (Response, Context, etc.)
    ├── anthropic/             Anthropic (Claude) implementation
    └── factory.go             Provider factory for instantiation
    ↓
internal/context               Context builders
    └── builder.go             Build context from project/environment
    ↓
internal/config                Configuration management
    └── config.go              Load/save configuration
```

### Provider Pattern

The provider pattern allows How to support multiple AI services with a unified interface:

```go
// Provider interface that all implementations must satisfy
type Provider interface {
    SendPrompt(prompt string, context *Context) (*Response, error)
    SendPromptStream(prompt string, context *Context) (<-chan StreamResponse, error)
    ValidateConfig() error
    GetInfo() ProviderInfo
    GetCapabilities() Capabilities
    GetModels() ([]string, error)
}
```

### Adding a New Provider

To add support for a new AI provider:

1. **Create provider directory**: `pkg/providers/myprovider/`

2. **Implement the Provider interface**:

```go
package myprovider

import "github.com/Codilas/how/pkg/providers"

type MyProvider struct {
    // Your provider fields
}

func (p *MyProvider) SendPrompt(prompt string, context *providers.Context) (*providers.Response, error) {
    // Implementation
}

func (p *MyProvider) SendPromptStream(prompt string, context *providers.Context) (<-chan providers.StreamResponse, error) {
    // Streaming implementation
}

func (p *MyProvider) ValidateConfig() error {
    // Validate configuration
}

func (p *MyProvider) GetInfo() providers.ProviderInfo {
    // Return provider metadata
}

func (p *MyProvider) GetCapabilities() providers.Capabilities {
    // Return supported features
}

func (p *MyProvider) GetModels() ([]string, error) {
    // Return available models
}
```

3. **Register in factory**: Update `pkg/providers/factory.go` to instantiate your provider

4. **Add tests**: Create comprehensive unit tests in `myprovider_test.go`

5. **Update documentation**: Add provider-specific docs to configuration section

### Development Setup

Set up your development environment:

```bash
# Install dependencies
make deps

# Setup development tools (golangci-lint, etc.)
make setup-dev

# Build locally
make build

# Run tests
make test

# Run with race detection
make test-race

# Lint code
make lint

# Format code
make fmt

# Development build
make dev
./bin/how "test query"
```

### Project Structure

```
how/
├── cmd/
│   └── how/                 CLI entry point
│       └── main.go
├── internal/
│   ├── cli/                 Command implementations
│   │   ├── root.go
│   │   ├── setup.go
│   │   └── providers.go
│   ├── config/              Configuration handling
│   │   └── config.go
│   ├── context/             Context builders
│   │   └── builder.go
│   └── manager/             State management
│       └── history.go
├── pkg/
│   ├── providers/           Provider pattern
│   │   ├── interface.go     Core interface
│   │   ├── types.go         Shared types
│   │   ├── anthropic/       Anthropic implementation
│   │   └── errors.go        Provider errors
│   ├── version/             Version information
│   └── text/                Text formatting utilities
├── .github/
│   ├── CONTRIBUTING.md      Contribution guidelines
│   ├── CODE_OF_CONDUCT.md   Community standards
│   └── SUPPORT.md           Support information
├── Makefile                 Build automation
├── go.mod                   Go module definition
└── README.md                This file
```

### Key Files

- **`cmd/how/main.go`** - Application entry point
- **`internal/cli/root.go`** - Root command and CLI setup
- **`pkg/providers/interface.go`** - Provider pattern interface
- **`pkg/providers/anthropic/`** - Anthropic provider implementation
- **`internal/context/builder.go`** - Context building logic

### Testing

Run the test suite:

```bash
# Run all tests
make test

# Run with coverage
go test -cover ./...

# Run specific package tests
go test -v ./internal/cli/...

# Run with race detector
make test-race
```

### Building Releases

Create release builds for multiple platforms:

```bash
make release
```

This creates binaries in the `releases/` directory for:
- Linux (amd64)
- macOS (amd64, arm64)
- Windows (amd64)

---

## 🤝 Contributing

We welcome contributions! Please see [CONTRIBUTING.md](.github/CONTRIBUTING.md) for:

- How to report bugs
- How to propose features
- Development workflow
- Code standards
- Pull request process

### Quick Contributing Guide

1. **Fork** the repository
2. **Create** a feature branch: `git checkout -b feature/my-feature`
3. **Commit** your changes: `git commit -am 'Add my feature'`
4. **Push** to the branch: `git push origin feature/my-feature`
5. **Open** a Pull Request

### Community Guidelines

This project adheres to the [Contributor Covenant Code of Conduct](.github/CODE_OF_CONDUCT.md). By participating, you are expected to uphold this code.

### Getting Help

- 📖 See [SUPPORT.md](.github/SUPPORT.md) for support options
- 💬 Open [GitHub Discussions](https://github.com/Codilas/how/discussions) for questions
- 🐛 Report [Issues](https://github.com/Codilas/how/issues) for bugs

---

## 🔒 Security

### Secure Practices

How implements several security measures:

- **API Keys**: Stored locally in `~/.config/how/config.yaml` with restricted file permissions (600)
- **No Telemetry**: How does not collect or send any usage data
- **No History Upload**: Conversation history is stored locally only
- **Dependency Management**: Regular updates and auditing of dependencies

### Reporting Security Issues

If you discover a security vulnerability, please **do not** open a public issue. Instead:

1. Email us at [info@codilas.com](mailto:info@codilas.com)
2. Include detailed information about the vulnerability
3. Allow time for us to respond and patch

See [SUPPORT.md](.github/SUPPORT.md) for more security contact information.

### Data Privacy

- Your API key is never stored on our servers
- Prompts are sent only to your configured AI provider
- Conversation history is stored locally on your machine
- How does not collect or track usage statistics

---

## 📄 License

How is licensed under the [MIT License](LICENSE). See the [LICENSE](LICENSE) file for full details.

Copyright © 2025 Codilas d.o.o

---

## Acknowledgments

Built with ❤️ using:
- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [Viper](https://github.com/spf13/viper) - Configuration management
- [Survey](https://github.com/AlecAivazis/survey) - Interactive prompts
- [Anthropic Claude](https://www.anthropic.com/) - AI capabilities

---

<div align="center">

**[⬆ back to top](#how---ai-shell-assistant)**

Made with ❤️ by [Codilas](https://codilas.com)

</div>
