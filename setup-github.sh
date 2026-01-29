#!/bin/bash
#
# GitHub Repository Setup Script
#
# This script helps you create the GitHub repository and push your code.
# Run this script after creating the repository on GitHub.

set -e

echo "kubectl-oidc-login - GitHub Setup"
echo "=================================="
echo ""

# Check if we're in the right directory
if [ ! -f "go.mod" ] || [ ! -d ".git" ]; then
    echo "Error: Please run this script from the project root directory"
    exit 1
fi

# Get GitHub username
read -p "Enter your GitHub username [ohauer]: " GITHUB_USER
GITHUB_USER=${GITHUB_USER:-ohauer}

REPO_NAME="kubectl-oidc-login"
REPO_URL="https://github.com/${GITHUB_USER}/${REPO_NAME}.git"

echo ""
echo "Repository URL: ${REPO_URL}"
echo ""
echo "Steps to complete:"
echo "1. Create repository on GitHub: https://github.com/new"
echo "   - Repository name: ${REPO_NAME}"
echo "   - Description: kubectl plugin for Keycloak authentication via device flow"
echo "   - Public or Private: Your choice"
echo "   - DO NOT initialize with README, .gitignore, or license"
echo ""
read -p "Press Enter after creating the repository on GitHub..."

echo ""
echo "Setting up remote..."
git remote remove origin 2>/dev/null || true
git remote add origin "${REPO_URL}"

echo "Pushing code to GitHub..."
git push -u origin main

echo "Pushing tags..."
git push --tags

echo ""
echo "✓ Repository setup complete!"
echo ""
echo "Your repository is now available at:"
echo "  ${REPO_URL%.git}"
echo ""
echo "Next steps:"
echo "1. Visit your repository on GitHub"
echo "2. Add a description and topics (kubernetes, keycloak, oidc, kubectl-plugin)"
echo "3. Enable GitHub Actions (optional)"
echo "4. Create releases from tags"
