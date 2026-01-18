# 🚀 How - AI Shell Assistant

[![Release](https://img.shields.io/github/v/release/Codilas/how?style=flat-square)](https://github.com/Codilas/how/releases)
[![Build Status](https://img.shields.io/github/actions/workflow/status/Codilas/how/release.yml?branch=main&style=flat-square&label=build)](https://github.com/Codilas/how/actions/workflows/release.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=flat-square)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.22.4-blue?style=flat-square)](https://golang.org/dl/)
[![Go Report Card](https://goreportcard.com/badge/github.com/Codilas/how?style=flat-square)](https://goreportcard.com/report/github.com/Codilas/how)

An intelligent shell assistant that helps you with commands, explanations, and code generation directly from your terminal.

---

## 📋 Table of Contents

- [Why How?](#-why-how)
- [Features](#-features)
- [Installation](#-installation)
- [Usage](#-usage)
- [Configuration](#-configuration)
- [Supported Platforms](#-supported-platforms)
- [Contributing](#-contributing)
- [Troubleshooting](#-troubleshooting)
- [FAQ](#-faq)
- [Acknowledgments](#-acknowledgments)
- [License](#-license)

---

## 💡 Why How?

**How** is designed to be your intelligent terminal companion. Whether you're a seasoned DevOps engineer or a beginner developer, How helps you:

### 🎯 Key Differentiators

- **Context-Aware Intelligence**: How understands your project structure, recent command history, and environment. It detects your tech stack, Git repository status, and provides tailored suggestions.

- **Multi-Provider Support**: While we start with Anthropic (Claude), How is built for flexibility. Use Claude today, switch to OpenAI or local models tomorrow without changing your workflow.

- **Conversation Memory**: How maintains conversation context across multiple queries, allowing you to have natural, flowing discussions about your code and infrastructure rather than isolated Q&A.

- **Command Intelligence**: Get intelligent command suggestions with explanations, validation, and optional execution directly from your terminal.

- **Rich Output Formatting**: Syntax highlighting, structured formatting, and contextual information make responses easy to read and understand.

---

## ✨ Features

- **Context-aware AI assistance** - Understands your current directory, recent commands, environment, and project structure
- **Multiple input methods** - Natural language queries, command explanations, and code generation in your preferred language
- **Multi-provider support** - Works with Claude (Anthropic), with planned support for GPT-4 and local models
- **Conversation memory** - Maintains context across related questions for more natural interactions
- **Command integration** - Suggests commands with explanations and optional execution
- **Rich formatting** - Syntax highlighting, code block formatting, and structured output
- **Git-aware** - Understands your repository status and provides relevant suggestions
- **Project detection** - Automatically identifies project type and technology stack

---

## 📦 Installation

### Quick Install

The fastest way to get started:

```bash
curl -sSL https://raw.githubusercontent.com/Codilas/how/main/scripts/install.sh | sh
```

This script will:
- Detect your platform and architecture
- Download the latest release
- Install to `~/.local/bin`
- Run the setup wizard

### From Source

If you prefer to build from source:

```bash
git clone https://github.com/Codilas/how.git
cd how
make install
```

This will build the binary and install it to `~/.local/bin`.

### Manual Binary Download

Download pre-built binaries from [GitHub Releases](https://github.com/Codilas/how/releases):

```bash
# Make the binary executable
chmod +x how

# Move to your PATH
mv how ~/.local/bin/
```

### System-Wide Installation

To install for all users on your system:

```bash
# From source
git clone https://github.com/Codilas/how.git
cd how
make install-system

# Or manually
sudo mv how /usr/local/bin/
```

### Platform-Specific Notes

#### macOS (Intel/Apple Silicon)

Both Apple Silicon (ARM64) and Intel (AMD64) architectures are fully supported:

```bash
# ARM64 (M1, M2, M3, etc.)
curl -sSL https://raw.githubusercontent.com/Codilas/how/main/scripts/install.sh | sh
# Auto-detects your architecture

# Or manually:
# Download darwin-arm64 build from releases
```

```bash
# Intel (x86_64)
# Download darwin-amd64 build from releases
```

#### Linux

Supports both AMD64 and ARM64 architectures:

```bash
# AMD64 (most common)
curl -sSL https://raw.githubusercontent.com/Codilas/how/main/scripts/install.sh | sh

# ARM64 (Raspberry Pi, etc.)
# Auto-detected by install script
```

#### PATH Configuration

If `~/.local/bin` is not in your PATH, add it to your shell configuration:

```bash
# For bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc

# For zsh
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc

# For fish
set -Ua fish_user_paths ~/.local/bin
```

---

## 🎯 Usage

### Basic Syntax

```bash
how "<your question or request>"
how "your question"  # Spaces are supported
how your question    # Arguments are joined together
```

### 📚 Examples

#### 1. Ask Questions and Get Explanations

```bash
# Explain a concept
how explain kubernetes pods

# Understand differences
how what is the difference between TCP and UDP

# Get theory
how "explain OAuth 2.0 flow"
```

#### 2. Generate Commands

```bash
# Find files by size
how find files larger than 1GB

# Monitor system resources
how "show me CPU and memory usage"

# Network diagnostics
how check network connectivity
```

#### 3. Help with Shell Scripting

```bash
# Backup automation
how write a bash script to backup MySQL databases

# Log processing
how "create a script to rotate logs"

# File operations
how script to find and delete files older than 30 days
```

#### 4. Generate Code

```bash
# Python validation
how create a Python function to validate email addresses

# JSON parsing
how write Go code to parse and process JSON files

# API clients
how "create a Node.js function to call REST API"
```

#### 5. Git and Deployment Questions

```bash
# Version control
how "best practices for Git workflow"

# Deployment strategies
how "how do I deploy this application?"
cd my-project && how "deploy this"  # Context-aware!

# Docker
how create a Dockerfile for a Node.js app
```

#### 6. Provider Switching

```bash
# Switch to a different AI provider
how switch provider

# See available providers
how list providers

# Configure a new provider
how setup
```

#### 7. Context-Aware Assistance

```bash
# How detects your project type
cd my-python-project/
how "what's the best way to structure this?"

cd my-go-service/
how "how do I add error handling?"

# Includes recent git history
how "what did we just change?"
```

#### 8. Command Help and Explanations

```bash
# Understand complex commands
how explain this: find . -type f -name "*.go" -exec grep -l "panic" {} \;

# Learn sed/awk
how show me how to use awk to parse CSV

# Regex help
how explain this regex: ^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$
```

#### 9. Development Setup

```bash
# Environment setup
how "setup Python development environment"

# Dependency management
how install dependencies for this project

# Debugging
how debug Python code with pdb
```

#### 10. Infrastructure and DevOps

```bash
# Docker
how "write a docker-compose file for development"

# Kubernetes
how deploy this application to Kubernetes

# Configuration
how "manage secrets in CI/CD pipeline"
```

---

## 🔧 Configuration

### Setup Wizard

The easiest way to configure How is to run the interactive setup:

```bash
how setup
```

This will:
- Guide you through provider selection
- Collect API keys and credentials
- Configure default preferences
- Test the connection

### Configuration Directory

How stores configuration in `~/.config/how/`:

```
~/.config/how/
├── config.yaml          # Main configuration file
└── history.json         # Conversation history (optional)
```

### Configuration Structure

Example `~/.config/how/config.yaml`:

```yaml
# Currently active provider
currentProvider: anthropic

# Provider configurations
providers:
  anthropic:
    type: anthropic
    apiKey: sk-ant-...
    model: claude-3-sonnet-20240229
    maxTokens: 4096
    temperature: 0.7

# Context settings - what information How includes
context:
  includeFiles: true           # Include file content from current directory
  includeHistory: 10           # Last N commands from shell history
  includeEnvironment: true     # Include environment variables
  includeGit: true             # Include git status and recent commits
  maxContextSize: 32000        # Maximum context size in characters

# Display settings
display:
  syntaxHighlight: true        # Enable syntax highlighting in output
  showContext: false           # Show what context was included
  emoji: true                  # Use emojis in output
  color: true                  # Use colored output

# History settings
history:
  enabled: true                # Enable conversation history
  maxMessages: 100             # Keep last N messages
```

### Provider Setup

#### Anthropic (Claude)

Get your API key from [console.anthropic.com](https://console.anthropic.com):

```bash
how setup
# When prompted, select "Anthropic"
# Paste your API key when asked
```

Or manually configure:

```yaml
providers:
  anthropic:
    type: anthropic
    apiKey: sk-ant-YOUR_API_KEY_HERE
    model: claude-3-sonnet-20240229
    maxTokens: 4096
    temperature: 0.7
```

#### OpenAI (Planned)

Support for GPT-4 and other OpenAI models is coming soon. Configuration will look like:

```yaml
providers:
  openai:
    type: openai
    apiKey: sk-proj-...
    model: gpt-4
    baseUrl: https://api.openai.com/v1
    maxTokens: 8192
```

#### Local Models (Planned)

Run How with local models (Ollama, LM Studio, etc.):

```yaml
providers:
  local:
    type: local
    baseUrl: http://localhost:11434
    model: llama2
    maxTokens: 4096
```

### Configuration Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `currentProvider` | string | `anthropic` | Active AI provider |
| `includeFiles` | bool | `true` | Include project files in context |
| `includeHistory` | int | `10` | Include last N shell commands |
| `includeEnvironment` | bool | `true` | Include environment variables |
| `includeGit` | bool | `true` | Include git repository info |
| `maxContextSize` | int | `32000` | Maximum context bytes |
| `syntaxHighlight` | bool | `true` | Enable syntax highlighting |
| `showContext` | bool | `false` | Show included context |
| `emoji` | bool | `true` | Use emojis in output |
| `color` | bool | `true` | Use colored output |

---

## 🖥️ Supported Platforms

How is built for modern operating systems with full support across architectures:

| Platform | Architectures | Status |
|----------|---------------|--------|
| **macOS** | ARM64 (M1/M2/M3), AMD64 (Intel) | ✅ Fully Supported |
| **Linux** | AMD64, ARM64 | ✅ Fully Supported |
| **Windows** | AMD64 | ⏳ Coming Soon |

### Minimum Requirements

- macOS 10.13+
- Ubuntu 18.04+ / RHEL 8+ / Debian 10+
- ~10 MB disk space
- Go 1.22+ (if building from source)

---

## 🤝 Contributing

We'd love your contributions! Whether it's bug reports, feature requests, or code improvements, please get involved.

### Quick Start

1. Check out our [Contributing Guidelines](.github/CONTRIBUTING.md)
2. Read our [Code of Conduct](.github/CODE_OF_CONDUCT.md)
3. Review [Getting Help & Support](.github/SUPPORT.md)

### Development Setup

```bash
# Setup development environment
make setup-dev

# Build the project
make build

# Run tests
make test

# Run linter
make lint

# Development mode with hot reload
make dev
./bin/how "test prompt"
```

### Project Structure

```
how/
├── cmd/how/              # Application entry point
├── internal/
│   ├── cli/              # CLI commands (root, setup, providers, etc.)
│   ├── config/           # Configuration management
│   ├── context/          # Context gathering (git, project, history)
│   └── manager/          # Provider factory and management
├── pkg/
│   ├── providers/        # AI provider implementations
│   ├── extractor/        # Command extraction utilities
│   ├── text/             # Text formatting and display
│   └── version/          # Version information
├── scripts/              # Installation and utility scripts
└── .github/              # GitHub-specific files (workflows, templates)
```

### Key Technologies

- **Cobra**: Command-line interface framework
- **Viper**: Configuration management
- **Survey**: Interactive CLI prompts
- **Go**: Programming language (1.22.4+)

---

## 🐛 Troubleshooting

### Common Issues

#### API Key Not Set

```
Error: API key not configured
```

**Solution:**
```bash
how setup
# Follow the interactive setup to add your API key
```

Or manually edit `~/.config/how/config.yaml`:
```yaml
providers:
  anthropic:
    apiKey: sk-ant-YOUR_KEY_HERE
```

#### Provider Not Found

```
Error: provider not found
```

**Solution:**
```bash
# List available providers
how providers list

# Make sure your provider is configured
how setup
```

#### PATH Issues

```
how: command not found
```

**Solution:**
```bash
# Add ~/.local/bin to PATH
export PATH="$HOME/.local/bin:$PATH"

# Make persistent (add to ~/.bashrc, ~/.zshrc, etc.)
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

#### Configuration File Issues

```
Error: failed to read config
```

**Solution:**
```bash
# Verify config directory exists
mkdir -p ~/.config/how

# Regenerate config
how setup

# Check permissions
ls -la ~/.config/how/
```

#### Network Connectivity

```
Error: connection refused / timeout
```

**Solution:**
- Verify your API key is valid
- Check internet connection: `ping api.anthropic.com`
- Review firewall settings
- Check proxy configuration if applicable

---

## ❓ FAQ

### Q: How do I change AI providers?

A: Use the setup wizard:
```bash
how setup
```

Or manually edit `~/.config/how/config.yaml` and change `currentProvider`.

### Q: Where is my configuration stored?

A: Configuration is stored in `~/.config/how/config.yaml`

You can also view it:
```bash
cat ~/.config/how/config.yaml
```

### Q: How much does it cost to use How?

A: How is free and open-source! Costs depend on your chosen AI provider:
- **Anthropic (Claude)**: Pay-as-you-go API pricing
- **Local models**: Free (Ollama, LM Studio)
- **Future providers**: Varies

### Q: Is my data private?

A: Your data privacy depends on your provider:
- **Anthropic**: Check [their privacy policy](https://www.anthropic.com/privacy)
- **Local models**: Completely private, runs locally
- Your local configuration and history stay on your machine

### Q: Can I use How with multiple providers?

A: Yes! Configure multiple providers in `~/.config/how/config.yaml` and switch between them:
```bash
how setup  # To add more providers
```

Then switch:
```bash
how switch provider
```

### Q: Does How work offline?

A: Not with cloud providers (Claude, GPT-4), but with planned local model support it will!

### Q: How do I uninstall How?

A: Simply remove the binary:
```bash
rm ~/.local/bin/how
```

And optionally delete configuration:
```bash
rm -rf ~/.config/how
```

### Q: Can I contribute improvements?

A: Absolutely! Check out [Contributing Guidelines](.github/CONTRIBUTING.md)

### Q: How does context awareness work?

A: How automatically gathers:
- Your current directory structure
- Recent shell commands (configurable)
- Git repository status
- Environment variables (configurable)
- Project type detection

This helps provide more relevant and accurate suggestions. You can customize what gets included in `~/.config/how/config.yaml` under the `context` section.

### Q: What if I want to use How in scripts?

A: How is designed for interactive terminal use, but you can call it from scripts:
```bash
#!/bin/bash
result=$(how "optimize this SQL query")
echo "$result"
```

---

## 🙏 Acknowledgments

How is built on the shoulders of giants:

- **[Anthropic](https://www.anthropic.com/)** - Claude AI powering intelligent suggestions
- **[Cobra](https://github.com/spf13/cobra)** - CLI framework
- **[Viper](https://github.com/spf13/viper)** - Configuration management
- **[Survey](https://github.com/AlecAivazis/survey)** - Interactive prompts
- **Open Source Community** - For inspiration and feedback

Special thanks to all our contributors and users who help make How better every day!

---

## 📄 License

How is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

### What this means:

✅ **You can**:
- Use How commercially and privately
- Modify and distribute How
- Use How in closed-source applications

⚠️ **You must**:
- Include the original license and copyright notice
- State significant changes made to the code

❌ **You cannot**:
- Hold the authors liable for issues or damages
- Remove the license or copyright notice

For more details, see [MIT License](https://choosealicense.com/licenses/mit/).

---

## 📞 Support

- 📖 **Documentation**: Check [README.md](README.md) and [SUPPORT.md](.github/SUPPORT.md)
- 🐛 **Bug Reports**: [GitHub Issues](https://github.com/Codilas/how/issues)
- 💬 **Feature Requests**: [GitHub Discussions](https://github.com/Codilas/how/discussions)
- 📧 **Commercial Support**: [info@codilas.com](mailto:info@codilas.com)

---

Made with ❤️ by [Codilas](https://codilas.com)
