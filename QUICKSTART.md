# kubetab Quick Start Guide

Get up and running with kubetab in 5 minutes.

## Installation

```bash
# Clone and build
git clone https://github.com/eladnoor/kubetab.git
cd kubetab
make install
```

This installs `kubetab` to `~/.local/bin/kubetab`. Make sure this directory is in your PATH.

## Setup

### Where to put the snippet (your setup)
- Your zsh config lives in `/Users/elad/.config/zsh/.zshlocal`.
- If you use a different file (e.g., `~/.zshrc`), place the snippet there instead.

### Critical: do NOT hardcode KUBECONFIG
- If you export `KUBECONFIG=$HOME/.kube/config` in your shell config, all tabs will share that file, defeating isolation.
- Remove/comment any global `export KUBECONFIG=...` lines. Let kubetab set KUBECONFIG per tab.

### Add this block to `/Users/elad/.config/zsh/.zshlocal`

```zsh
# kubetab - per-tab kubeconfig isolation
if [[ -o interactive && -n "$ITERM_SESSION_ID" ]]; then
  eval "$(kubetab init --shell zsh --preserve ns)"
  alias kc='kubecm --config "$KUBECONFIG"'  # optional convenience
fi
```

After editing, open a **new** terminal tab/window (or `source ~/.config/zsh/.zshlocal`) so it takes effect.

## Verify Installation

Open a new terminal tab and check:

```bash
# Should point to a tab-specific config
echo $KUBECONFIG
# Example: /Users/you/.kube/sessions/kubeconfig.w0t0p0.yaml

# Check status
kubetab status
```

You should see output showing your session ID, config paths, and watcher status.

## Basic Usage

### Switch contexts independently in each tab

**Tab 1:**
```bash
kubectl config use-context production
kubectl config set-context --current --namespace=prod-app
kubectl get pods
```

**Tab 2 (independent):**
```bash
kubectl config use-context development
kubectl config set-context --current --namespace=dev-app
kubectl get pods
```

Each tab maintains its own context and namespace!

### Using kubecm (if installed)

**Tab 1:**
```bash
kc switch production
kc ns prod-app
```

**Tab 2:**
```bash
kc switch development
kc ns dev-app
```

### Check current configuration

```bash
# See which config file you're using
kubetab status

# View watcher logs
tail -f ~/.kube/sessions/kubetab.*.log
```

### Clean up old sessions

```bash
# See what would be cleaned
kubetab cleanup --dry-run

# Actually clean up
kubetab cleanup
```

## How It Works

1. **Each tab gets its own kubeconfig file**
   - Located in `~/.kube/sessions/kubeconfig.<session-id>.yaml`
   - Isolated from other tabs

2. **Base config is automatically synced**
   - Your main `~/.kube/config` is the source of truth
   - Changes propagate to all tabs automatically
   - A background watcher monitors for changes

3. **Tab-local changes are preserved**
   - When you switch context or namespace in a tab
   - That change persists even when base config updates
   - Other tabs are not affected

## Common Workflows

### Multi-environment development

```bash
# Terminal Tab 1 - Production monitoring
kubectl config use-context prod
kubectl config set-context --current --namespace=monitoring
watch kubectl get pods

# Terminal Tab 2 - Staging deployment
kubectl config use-context staging
kubectl config set-context --current --namespace=app
kubectl apply -f deployment.yaml

# Terminal Tab 3 - Development testing
kubectl config use-context dev
kubectl config set-context --current --namespace=default
kubectl port-forward svc/app 8080:80
```

All three tabs work independently without interfering with each other!

### Updating base config

When you update your base kubeconfig (e.g., adding a new cluster):

```bash
# Add new cluster to ~/.kube/config
kubectl config set-cluster new-cluster --server=https://new.example.com

# All tabs automatically get the new cluster within ~2 seconds
# Your existing context/namespace selections in each tab are preserved
```

## Troubleshooting

### KUBECONFIG still shows ~/.kube/config
- You still have a global `export KUBECONFIG=...` in your shell config. Remove/comment it so kubetab can set a per-tab value.
- Open a fresh tab after changes.

### Init hangs or is slow
- Current build skips kubeconfig validation to avoid triggering exec auth plugins (e.g., cloud/eks helpers).
- Test without watcher to isolate: `kubetab init --watch off --print env`
- Then re-enable watcher once confirmed.

### "KUBECONFIG not set"

Make sure you're in iTerm2 and `$ITERM_SESSION_ID` is set:

```bash
echo $ITERM_SESSION_ID
```

If empty, the shell initialization didn't run. Try:

```bash
source ~/.zshrc
```

### "Watcher not running"

Check logs:

```bash
kubetab status
tail -f ~/.kube/sessions/kubetab.*.log
```

Restart manually:

```bash
eval "$(kubetab init)"
```

### "Changes not syncing"

Check that base config is valid:

```bash
kubectl config view --raw
```

Force a refresh:

```bash
eval "$(kubetab init)"
```

### "Too many session files"

Clean up old sessions:

```bash
kubetab cleanup
```

## Advanced Configuration

### Preserve more than just namespaces

```zsh
# In ~/.zshrc, change preserve mode to 'all'
eval "$(kubetab init --shell zsh --preserve all)"
```

This preserves cluster and user overrides too (advanced use case).

### Disable watching

```zsh
# Only sync on shell startup, no background watcher
eval "$(kubetab init --shell zsh --watch off)"
```

### Change poll interval

```zsh
# Poll every 5 seconds instead of 2
eval "$(kubetab init --shell zsh --poll-interval 5s)"
```

### Use different base config

```zsh
# Use a different base kubeconfig
eval "$(kubetab init --shell zsh --base ~/my-configs/kubeconfig)"
```

## Next Steps

- Read the full [README.md](README.md) for detailed documentation
- Check [examples/](examples/) for more usage examples
- See [CONTRIBUTING.md](CONTRIBUTING.md) if you want to contribute

## Tips

1. **Use kubecm** for easier context switching: `brew install kubecm`
2. **Add to prompt** to see current context at a glance
3. **Use `kubetab status`** to debug issues
4. **Run `kubetab cleanup`** periodically to clean up old sessions

---

Happy Kubetab-ing! 🚀

