# Environment Setup Guide

> **MCP Server Workshop (2-Day)**
> Complete this setup guide before the workshop begins to ensure a smooth experience.

---

## Option 1: GitHub Codespaces (Recommended)

The fastest way to get started — everything is pre-configured in the cloud.

1. Click the **Codespaces badge** in the [README](./README.md)
2. Wait for the environment to build (usually under 2 minutes)
3. All tools, extensions, and dependencies are automatically installed

| Pros | Cons |
|------|------|
| Zero local setup required | Requires internet connection |
| Consistent environment for all participants | Free tier has usage limits |
| Pre-installed tools and extensions | |

**Estimated setup time: ~2 minutes**

---

## Option 2: Dev Containers (Local)

Run the same pre-configured environment locally using Docker.

### Prerequisites

1. **Install Docker Desktop**
   - Download from [docker.com](https://www.docker.com/products/docker-desktop/)
   - Ensure Docker is running before proceeding

2. **Install VS Code + Dev Containers Extension**
   ```bash
   code --install-extension ms-vscode-remote.remote-containers
   ```

### Steps

3. **Clone the repository**
   ```bash
   git clone https://github.com/shinyay/mcp-server-in-practice.git
   cd mcp-server-in-practice
   code .
   ```

4. **Reopen in Container**
   - When VS Code detects the `.devcontainer` configuration, click **"Reopen in Container"** in the notification prompt
   - Alternatively, open the Command Palette (`Ctrl+Shift+P` / `Cmd+Shift+P`) and select **Dev Containers: Reopen in Container**

5. Wait for the container to build and start

**Estimated setup time: ~5–10 minutes**

---

## Option 3: Manual Setup

If you prefer to set up your local environment manually, follow the sections below.

### Python Environment

```bash
# Install Python 3.12+
# macOS (Homebrew)
brew install python@3.12

# Ubuntu/Debian
sudo apt update && sudo apt install -y python3.12 python3.12-venv

# Verify installation
python3 --version  # Should output Python 3.12.x or higher
```

```bash
# Install uv (recommended package manager)
curl -LsSf https://astral.sh/uv/install.sh | sh

# Restart your shell or source the profile
source ~/.bashrc  # or ~/.zshrc

# Verify uv installation
uv --version
```

```bash
# Install Python MCP dependencies
uv pip install fastmcp httpx python-dotenv
```

### Java Environment

```bash
# Install JDK 21+
# macOS (Homebrew)
brew install openjdk@21

# Ubuntu/Debian
sudo apt update && sudo apt install -y openjdk-21-jdk

# Verify installation
java --version   # Should output OpenJDK 21.x or higher
```

```bash
# Install Maven
# macOS (Homebrew)
brew install maven

# Ubuntu/Debian
sudo apt update && sudo apt install -y maven

# Verify installation
mvn --version    # Should output Apache Maven 3.9.x or higher
```

> **Note:** Ensure `JAVA_HOME` is set correctly. See [Troubleshooting](#troubleshooting) if you encounter issues.

### Node.js / TypeScript Environment

```bash
# Install Node.js 22+
# macOS (Homebrew)
brew install node@22

# Ubuntu/Debian
curl -fsSL https://deb.nodesource.com/setup_22.x | sudo -E bash - && sudo apt-get install -y nodejs

# Verify installation
node --version    # Node.js 22+
npm --version     # npm 10+
```

```bash
# Install TypeScript and MCP SDK globally
npm install -g typescript @modelcontextprotocol/sdk

# Verify installation
npx tsc --version # TypeScript 5+
```

### Go Environment

```bash
# Install Go 1.22+
# macOS (Homebrew)
brew install go

# Ubuntu/Debian
snap install go --classic

# Or download from https://go.dev/dl/

# Verify installation
go version    # Go 1.22+
```

### .NET / C# Environment

```bash
# Install .NET 9+
# macOS (Homebrew)
brew install dotnet

# Ubuntu/Debian
curl -sSL https://dot.net/v1/dotnet-install.sh | bash /dev/stdin --channel 9.0

# Verify installation
dotnet --version  # .NET 9+
```

### Azure CLI

```bash
# Install Azure CLI
# macOS (Homebrew)
brew install azure-cli

# Ubuntu/Debian
curl -sL https://aka.ms/InstallAzureCLIDeb | sudo bash

# Verify installation
az --version
```

```bash
# Login to Azure
az login

# Verify your subscription
az account show
```

### GitHub CLI

```bash
# Install GitHub CLI
# macOS (Homebrew)
brew install gh

# Ubuntu/Debian
sudo apt install -y gh

# Verify installation
gh --version
```

### VS Code Extensions

Install the required extensions using the following commands:

```bash
# GitHub Copilot
code --install-extension github.copilot

# GitHub Copilot Chat
code --install-extension github.copilot-chat

# Python
code --install-extension ms-python.python

# Extension Pack for Java
code --install-extension vscjava.vscode-java-pack

# Azure Container Apps
code --install-extension ms-azuretools.vscode-azurecontainerapps

# Docker
code --install-extension ms-azuretools.vscode-docker

# C# Dev Kit
code --install-extension ms-dotnettools.csdevkit

# Go
code --install-extension golang.go
```

Or install all at once:

```bash
code --install-extension github.copilot \
     --install-extension github.copilot-chat \
     --install-extension ms-python.python \
     --install-extension vscjava.vscode-java-pack \
     --install-extension ms-azuretools.vscode-azurecontainerapps \
     --install-extension ms-azuretools.vscode-docker \
     --install-extension ms-dotnettools.csdevkit \
     --install-extension golang.go
```

| Extension | ID | Purpose |
|---|---|---|
| GitHub Copilot | `github.copilot` | AI-powered code completion |
| GitHub Copilot Chat | `github.copilot-chat` | AI chat interface in VS Code |
| Python | `ms-python.python` | Python language support |
| Extension Pack for Java | `vscjava.vscode-java-pack` | Java language support & debugging |
| Azure Container Apps | `ms-azuretools.vscode-azurecontainerapps` | Deploy to Azure Container Apps |
| Docker | `ms-azuretools.vscode-docker` | Docker file support & management |
| C# Dev Kit | `ms-dotnettools.csdevkit` | C# / .NET language support |
| Go | `golang.go` | Go language support |

---

## GitHub Personal Access Token

A GitHub Personal Access Token (PAT) is required for API access during the workshop.

### Step-by-Step Instructions

1. Go to [github.com](https://github.com) → **Settings** → **Developer settings** → **Personal access tokens** → **Fine-grained tokens**
2. Click **"Generate new token"**
3. Configure the token:
   - **Token name:** `mcp-workshop`
   - **Expiration:** Set to at least 7 days
   - **Repository access:** Select **"All repositories"** or the specific workshop repository
   - **Permissions:**
     - Repository permissions → **Contents:** Read and write
     - Repository permissions → **Metadata:** Read-only
4. Click **"Generate token"**
5. **Copy the token immediately** — you won't be able to see it again

### Set as Environment Variable

```bash
# Add to your shell profile (~/.bashrc, ~/.zshrc, etc.)
export GITHUB_TOKEN=ghp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx

# Apply the change
source ~/.bashrc  # or ~/.zshrc

# Verify
echo $GITHUB_TOKEN
```

> **⚠️ Security:** Never commit your token to source control. Use environment variables or a `.env` file (which is `.gitignore`d).

---

## Azure Subscription Setup

### Getting a Free Azure Subscription

- **Free account:** Sign up at [azure.microsoft.com/free](https://azure.microsoft.com/free/) for $200 credits (valid for 30 days)
- **Visual Studio subscription:** Check if your organization provides Azure credits through VS Enterprise/Professional
- **Workshop-provided:** Your instructor may provide temporary Azure credentials

### Required Resource Providers

Register the following resource providers in your subscription:

```bash
az provider register --namespace Microsoft.App
az provider register --namespace Microsoft.OperationalInsights
az provider register --namespace Microsoft.ContainerRegistry

# Verify registration status
az provider show --namespace Microsoft.App --query "registrationState" -o tsv
az provider show --namespace Microsoft.OperationalInsights --query "registrationState" -o tsv
az provider show --namespace Microsoft.ContainerRegistry --query "registrationState" -o tsv
```

### Recommended Region

| Region | ID | Notes |
|---|---|---|
| **Japan East** | `japaneast` | Recommended for participants in Asia-Pacific |
| **East US** | `eastus` | Recommended for participants in Americas/Europe |

```bash
# Set your default region (choose one)
az configure --defaults location=japaneast
# or
az configure --defaults location=eastus
```

---

## Verification Checklist

Run the following commands to verify your environment is ready:

```bash
python3 --version          # ✅ Python 3.12+
java --version             # ✅ JDK 21+
mvn --version              # ✅ Maven 3.9+
node --version             # ✅ Node.js 22+
npx tsc --version          # ✅ TypeScript 5+
go version                 # ✅ Go 1.22+
dotnet --version           # ✅ .NET 9+
az --version               # ✅ Azure CLI 2.x
gh --version               # ✅ GitHub CLI
docker --version           # ✅ Docker
code --version             # ✅ VS Code
echo $GITHUB_TOKEN         # ✅ Token is set
```

**All checks should pass before attending the workshop.**

You can also run this one-liner to quickly check all tools:

```bash
echo "=== Environment Verification ===" && \
python3 --version 2>&1 && \
java --version 2>&1 | head -1 && \
mvn --version 2>&1 | head -1 && \
node --version 2>&1 && \
npx tsc --version 2>&1 && \
go version 2>&1 && \
dotnet --version 2>&1 && \
az --version 2>&1 | head -1 && \
gh --version 2>&1 | head -1 && \
docker --version 2>&1 && \
code --version 2>&1 | head -1 && \
echo "GITHUB_TOKEN: $(if [ -n "$GITHUB_TOKEN" ]; then echo 'Set ✅'; else echo 'Not set ❌'; fi)" && \
echo "=== Verification Complete ==="
```

---

## Troubleshooting

### Python Version Too Old

**Problem:** `python3 --version` shows a version below 3.12.

**Solution:**

```bash
# macOS
brew install python@3.12
brew link python@3.12

# Ubuntu/Debian — use deadsnakes PPA
sudo add-apt-repository ppa:deadsnakes/ppa
sudo apt update
sudo apt install -y python3.12 python3.12-venv
```

If multiple Python versions are installed, use `python3.12` explicitly or update your `PATH`.

---

### Java `JAVA_HOME` Not Set

**Problem:** `mvn --version` or other Java tools report `JAVA_HOME is not set`.

**Solution:**

```bash
# Find your Java installation
# macOS
/usr/libexec/java_home -V

# Linux
update-alternatives --list java

# Set JAVA_HOME (add to ~/.bashrc or ~/.zshrc)
export JAVA_HOME=$(/usr/libexec/java_home -v 21)  # macOS
export JAVA_HOME=/usr/lib/jvm/java-21-openjdk-amd64  # Linux

# Apply
source ~/.bashrc  # or ~/.zshrc
```

---

### Azure CLI Login Issues

**Problem:** `az login` fails or times out.

**Solution:**

```bash
# Use device code flow (works in remote/headless environments)
az login --use-device-code

# If behind a corporate proxy, set proxy environment variables
export HTTPS_PROXY=http://proxy.example.com:8080

# Clear cached credentials and retry
az account clear
az login
```

---

### Docker Permission Issues on Linux

**Problem:** `docker` commands fail with `permission denied`.

**Solution:**

```bash
# Add your user to the docker group
sudo usermod -aG docker $USER

# Apply group change (log out and back in, or run)
newgrp docker

# Verify
docker run hello-world
```

> **Note:** You may need to log out and log back in for group changes to take effect.

---

### VS Code Extension Conflicts

**Problem:** Extensions fail to install or conflict with each other.

**Solution:**

```bash
# List installed extensions
code --list-extensions

# Uninstall a conflicting extension
code --uninstall-extension <extension-id>

# Clear VS Code extension cache (if issues persist)
rm -rf ~/.vscode/extensions/<extension-folder>

# Reinstall all required extensions
code --install-extension github.copilot \
     --install-extension github.copilot-chat \
     --install-extension ms-python.python \
     --install-extension vscjava.vscode-java-pack \
     --install-extension ms-azuretools.vscode-azurecontainerapps \
     --install-extension ms-azuretools.vscode-docker
```

---

## Need Help?

If you run into issues not covered here:

1. Check the [GitHub Issues](../../issues) for known problems
2. Ask your workshop instructor
3. Open a new issue with the `setup-help` label
