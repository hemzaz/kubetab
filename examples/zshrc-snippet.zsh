# kubetab - Per-terminal-tab kubeconfig isolation
# Add this to your zsh config (e.g., ~/.config/zsh/.zshlocal or ~/.zshrc)

# Initialize kubetab for interactive shells in iTerm2
if [[ -o interactive && -n "$ITERM_SESSION_ID" ]]; then
    # Only initialize if kubetab is installed
    if command -v kubetab &> /dev/null; then
        eval "$(kubetab init --shell zsh --preserve ns)"
    fi
fi

# Convenient alias for kubecm that uses the tab-specific kubeconfig
alias kc='kubecm --config "$KUBECONFIG"'

# Optional: Add kubetab status to your prompt or show session info
# Uncomment the following to display current kubetab session in your prompt:
# RPROMPT='%F{blue}[k8s:$(basename "$KUBECONFIG" .yaml | sed "s/kubeconfig.//")]%f'

# Optional: Function to show current kubectl context and namespace
kctx() {
    echo "Kubeconfig: $KUBECONFIG"
    kubectl config current-context 2>/dev/null || echo "(no context set)"
    echo -n "Namespace: "
    kubectl config view --minify --output 'jsonpath={..namespace}' 2>/dev/null || echo "(default)"
}

# Optional: Function to manually trigger a refresh
krefresh() {
    eval "$(kubetab init --shell zsh --preserve ns)"
    echo "Kubeconfig refreshed for this tab"
}

