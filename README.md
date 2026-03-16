# How - AI Shell Assistant

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/go-1.22+-blue)](https://golang.org/dl/)
[![GitHub Release](https://img.shields.io/github/v/release/Codilas/how?include_prereleases)](https://github.com/Codilas/how/releases)

An intelligent shell assistant that helps you with commands, explanations, and code generation directly from your terminal. Powered by leading AI providers like Claude and GPT-4, HOW understands your project context and provides smart, relevant assistance.

## ✨ Features

### 🤖 AI-Powered Assistance
- **Context-aware AI assistance** - Understands your current directory, recent commands, environment, and git repository state
- **Multiple input methods** - Natural language prompts, command explanations, code generation, and interactive Q&A
- **Multi-provider support** - Works with Claude, GPT-4, and local models through an extensible provider pattern
- **Conversation memory** - Remembers context across related questions for coherent multi-turn interactions
- **Real-time streaming** - Optional real-time response streaming with `--stream` flag for immediate feedback

### 💻 Developer-Friendly
- **Command integration** - Intelligently suggests and optionally runs commands with safety indicators
- **Rich formatting** - Syntax highlighting, structured output with markdown support
- **Shell integration** - Direct integration with your shell environment
- **Project awareness** - Automatically detects project type (Python, Go, Node.js, etc.) and git metadata
- **Command history** - Learns from and accesses your command history for better suggestions

### 🛠️ Flexible Configuration
- **Easy setup wizard** - Interactive configuration with `how setup`
- **Multiple providers** - Switch between AI providers on-demand or set a default
- **Customizable behavior** - Configure emoji output, streaming, and display preferences
- **Safe by default** - Dangerous commands are flagged with warnings

## 🚀 Quick Start

### Installation

#### Quick Install (Recommended)
```bash
curl -sSL https://raw.githubusercontent.com/Codilas/how/main/scripts/install.sh | sh
```

#### From Source
```bash
git clone https://github.com/Codilas/how.git
cd how
make install
```

Then run the setup wizard:
```bash
how setup
```

### First Run

```bash
# Ask a question
how "how to find large files in Linux?"

# Generate code
how "write a Python function to validate email addresses"

# Explain a concept
how "explain the difference between HTTP and HTTPS"

# Get help with commands
how "how do I compress a folder?"
```

## 📖 Usage

### Basic Commands

```bash
# General questions and assistance
how explain Kubernetes pods
how what is the difference between TCP and UDP
how how do I check disk usage

# Code generation
how write a bash script to backup MySQL
how create a Python function to parse JSON
how generate a Go HTTP server example

# Command help
how find files larger than 1GB
how what is best way to check memory usage
how git commands for cherry-pick

# Context-aware assistance
cd my-python-project/
how "how do I deploy this?"  # Understands Python project structure
```

### Advanced Usage

#### Streaming Responses
Get real-time feedback as the AI generates responses:
```bash
how --stream "explain machine learning"
```

#### Verbose Output
See detailed information about context gathering and provider usage:
```bash
how --verbose "write a function to validate URLs"
```

#### Specify Provider
Use a specific AI provider instead of your default:
```bash
how --provider claude "explain quantum computing"
how -p gpt4 "write async Python code"
```

#### Combine Options
```bash
how --stream --verbose "generate a REST API in Go"
```

### Configuration

#### Initial Setup
Run the interactive setup wizard:
```bash
how setup
```

This will guide you through:
- Selecting your preferred AI provider (Claude, GPT-4, etc.)
- Entering your API key
- Configuring display preferences (emoji, colors, etc.)
- Setting context gathering options

#### Manual Configuration
Edit your config file at `~/.config/how/config.yaml`:

```yaml
# Current default provider
current_provider: claude

# Provider configurations
providers:
  claude:
    type: anthropic
    model: claude-3-5-sonnet-20241022
    api_key: your-api-key-here
    max_tokens: 2048
  gpt4:
    type: openai
    model: gpt-4
    api_key: your-openai-key
    max_tokens: 2048

# Display settings
display:
  emoji: true        # Show emojis in output
  colors: true       # Use colored output
  compact: true      # Use compact formatting

# Context gathering
context:
  git: true          # Include git information
  files: true        # Include file context
  history: true      # Include command history
  max_history: 20    # Number of recent commands to include
```

#### Manage Providers
View configured providers:
```bash
how providers
```

Install or update a provider:
```bash
how providers --install
```

## 🏗️ Architecture

### Design Patterns

HOW is built with clean architecture principles using several design patterns:

#### Provider Pattern
- **Location**: `pkg/providers/` and `internal/manager/`
- **Purpose**: Abstraction layer for different AI services (Claude, GPT-4, etc.)
- **Benefits**: Easy to add new providers, swap implementations, test with mocks

#### Factory Pattern
- **Location**: `internal/manager/factory.go`
- **Purpose**: Dynamic provider instantiation based on configuration
- **Benefits**: Centralized provider creation, dependency management

#### Command Pattern
- **Location**: `internal/cli/`
- **Purpose**: Encapsulation of CLI commands as objects
- **Framework**: Cobra CLI framework

### Project Structure

```
how/
├── cmd/
│   └── how/
│       └── main.go              # Entry point
├── internal/
│   ├── cli/                     # CLI command handlers (Cobra commands)
│   │   ├── root.go              # Main command with prompt handling
│   │   ├── setup.go             # Configuration setup wizard
│   │   ├── history.go           # Command history management
│   │   ├── providers.go         # Provider management
│   │   └── install.go           # Installation helpers
│   ├── config/
│   │   └── config.go            # Configuration loading and management
│   ├── context/
│   │   ├── context.go           # Context gathering orchestration
│   │   ├── git.go               # Git repository detection
│   │   ├── history.go           # Command history extraction
│   │   └── project.go           # Project type detection
│   └── manager/
│       ├── manager.go           # Provider manager
│       └── factory.go           # Provider factory
├── pkg/
│   ├── providers/               # Provider interfaces and implementations
│   │   ├── interface.go         # Provider interface definitions
│   │   └── anthropic/           # Claude/Anthropic implementation
│   ├── extractor/               # Command extraction from responses
│   ├── text/                    # Text formatting and parsing
│   └── version/                 # Version information
├── Makefile                     # Build and development commands
├── go.mod                       # Go module definition
└── README.md                    # This file
```

### Key Components

#### Context Gathering (`internal/context/`)
Automatically collects relevant information:
- **Git Context**: Repository name, current branch, commit history
- **File Context**: Project structure, key files
- **Shell Context**: Recent commands from history
- **Environment**: Current working directory, shell type

#### Provider Manager (`internal/manager/`)
- Handles provider registration and instantiation
- Manages provider lifecycle
- Switches between providers seamlessly

#### CLI Layer (`internal/cli/`)
- Processes user input and flags
- Orchestrates context gathering
- Handles response formatting and display

## 🛠️ Development

### Prerequisites
- Go 1.22 or higher
- Git

### Setup Development Environment

```bash
# Clone the repository
git clone https://github.com/Codilas/how.git
cd how

# Install dependencies
make deps

# Setup development tools
make setup-dev

# Build the project
make build

# Run tests
make test

# Lint code
make lint

# Run in development mode
make dev
./bin/how "test prompt"
```

### Development Workflow

```bash
# Make changes to code
# ... edit files ...

# Format code
make fmt

# Run tests
make test

# Lint and check for issues
make lint

# Build a development version
make dev

# Test the build
./bin/how "test query"
```

### Building Releases

Create multi-platform release builds:
```bash
make release
```

This generates binaries for:
- Linux (amd64)
- macOS (amd64, arm64)
- Windows (amd64)

## 🤝 Contributing

We welcome contributions from the community! Please see our detailed [Contributing Guidelines](.github/CONTRIBUTING.md) for information on:

- How to report bugs
- How to suggest features
- Pull request process
- Code of conduct
- Development standards

### Quick Contribution Steps

1. **Fork the repository** on GitHub
2. **Create a feature branch**: `git checkout -b feature/your-feature`
3. **Make your changes** following our code style
4. **Add tests** for new functionality
5. **Run the test suite**: `make test`
6. **Ensure code lints**: `make lint`
7. **Commit with clear messages**: `git commit -am 'Add your feature'`
8. **Push to your fork**: `git push origin feature/your-feature`
9. **Create a Pull Request** with a clear description

### Code Style

- **Naming**: Use `snake_case` for files, `camelCase` for functions
- **Imports**: Absolute imports following Go conventions
- **Patterns**: Prefer provider pattern, factory pattern, command pattern
- **Testing**: Write unit tests for new code
- **No globals**: Avoid global state and hardcoded configurations

### Testing

Run the full test suite:
```bash
make test
```

Run tests with race detection:
```bash
make test-race
```

## ❓ Troubleshooting

### Installation Issues

#### Command not found after installation
- **Issue**: `how` command not found after running `make install`
- **Solution**: 
  - Check that `~/.local/bin` is in your `PATH`
  - Add it if needed: `export PATH=$HOME/.local/bin:$PATH`
  - Add this line to your shell profile (`~/.bashrc`, `~/.zshrc`, etc.) to make it permanent

#### Permission denied errors
- **Issue**: Getting "permission denied" when running the installer
- **Solution**: 
  - For user installation: `make install` (no sudo needed)
  - For system-wide installation: `make install-system` (requires sudo)

### Configuration Issues

#### "No providers available" error
- **Issue**: `how` command fails with "No providers available"
- **Solution**: 
  - Run `how setup` to configure a provider
  - Make sure you have a valid API key for your chosen provider
  - Check that `~/.config/how/config.yaml` exists and is valid

#### Configuration file not found
- **Issue**: Cannot find or access config file
- **Solution**:
  - Run `how setup` to create a new configuration
  - Manually create the config directory: `mkdir -p ~/.config/how`
  - Ensure proper permissions: `chmod 700 ~/.config/how`

### Provider Issues

#### API key not working
- **Issue**: "Invalid API key" or "Unauthorized" errors
- **Solution**:
  - Verify your API key is correct in `~/.config/how/config.yaml`
  - Check that your API key hasn't expired or been revoked
  - Try running `how setup` again to update credentials
  - For Claude (Anthropic): Ensure your key starts with `sk-ant-`
  - For GPT-4 (OpenAI): Ensure your key starts with `sk-`

#### Rate limiting
- **Issue**: Getting rate limit errors
- **Solution**:
  - Wait a moment and try again
  - Check your provider's usage dashboard for limits
  - Consider upgrading your account for higher limits
  - Use the `--provider` flag to switch to another provider if available

### Runtime Issues

#### Responses seem generic or unhelpful
- **Issue**: Getting generic responses not aware of your project
- **Solution**:
  - Use `--verbose` flag to see what context is being gathered
  - Ensure git repository is properly initialized: `git init`
  - Check that recent history includes relevant commands
  - Try providing more specific prompts with details

#### Performance is slow
- **Issue**: Responses taking a long time
- **Solution**:
  - Use `--stream` flag for real-time feedback
  - Check your internet connection
  - Try with fewer context items (reduce history size in config)
  - Check if your provider has performance issues

#### Streaming not working
- **Issue**: `--stream` flag not producing streaming output
- **Solution**:
  - Not all providers support streaming - check your provider documentation
  - Ensure your API key has streaming permission enabled
  - Try the regular mode without `--stream` flag

### Command Extraction Issues

#### Suggested commands are incorrect
- **Issue**: Wrong or dangerous commands are suggested
- **Solution**:
  - Commands with safety warnings (⚠ symbol) should be reviewed before running
  - Never run suggested commands without understanding them
  - Report incorrect suggestions as issues on GitHub
  - Use the verbose flag to see the full AI response

#### No commands are suggested
- **Issue**: Not getting command suggestions in response
- **Solution**:
  - Check if the AI response actually contains command blocks
  - Use markdown code blocks with `bash` or `shell` language identifier: 
    ````bash
    command here
    ````
  - Try rephrasing your query to ask for specific commands

### Debug and Support

#### Enable verbose logging
Get detailed information about what `how` is doing:
```bash
how --verbose "your question here"
```

This will show:
- Which provider is being used
- Context being gathered
- Response metadata (tokens used, response time)

#### Check configuration
View your current configuration:
```bash
cat ~/.config/how/config.yaml
```

Make sure:
- `current_provider` matches a configured provider
- Provider has valid `api_key`
- All required fields are present

#### Get help
```bash
# Show general help
how --help

# Show help for a subcommand
how setup --help
how history --help
how providers --help
```

#### Reporting Issues
If you encounter a bug:
1. Check existing [GitHub Issues](https://github.com/Codilas/how/issues)
2. Provide:
   - Your OS and Go version: `go version`
   - HOW version: `how --version`
   - Exact error message and reproduction steps
   - Output from `how --verbose [your query]`
3. Create a new issue with the "Bug" label

## 📚 Additional Resources

- **[Contributing Guidelines](.github/CONTRIBUTING.md)** - How to contribute to the project
- **[Support Documentation](.github/SUPPORT.md)** - Getting help and reporting issues
- **[Code of Conduct](.github/CODE_OF_CONDUCT.md)** - Community standards
- **[License](LICENSE)** - MIT License

## 🔒 Security & Privacy

- **Local Configuration**: Your API keys are stored locally in `~/.config/how/`
- **No Telemetry**: HOW does not collect usage data
- **Context Privacy**: Context is only sent to your configured AI provider
- **Open Source**: Code is transparent and auditable

### Reporting Security Issues
If you discover a security vulnerability, please email [info@codilas.com](mailto:info@codilas.com) instead of using the public issue tracker.

## 📝 License

MIT License - see [LICENSE](LICENSE) file for details.

Copyright © 2025 Codilas d.o.o

---

Made with ❤️ by [Codilas](https://codilas.com)
