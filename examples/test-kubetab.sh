#!/bin/bash
# Example script demonstrating kubetab functionality
# This creates a test environment to show how kubetab works

set -e

echo "=== Kubetab Test Script ==="
echo ""

# Create a test kubeconfig
TEST_BASE="$HOME/.kube/config.test"
echo "Creating test base kubeconfig at $TEST_BASE..."

cat > "$TEST_BASE" << 'EOF'
apiVersion: v1
kind: Config
current-context: dev
clusters:
- name: dev-cluster
  cluster:
    server: https://dev.example.com:6443
- name: prod-cluster
  cluster:
    server: https://prod.example.com:6443
users:
- name: dev-user
  user:
    token: dev-token-123
- name: prod-user
  user:
    token: prod-token-456
contexts:
- name: dev
  context:
    cluster: dev-cluster
    user: dev-user
    namespace: default
- name: prod
  context:
    cluster: prod-cluster
    user: prod-user
    namespace: default
EOF

echo "✓ Test base kubeconfig created"
echo ""

# Initialize kubetab with test config
echo "Initializing kubetab with test config..."
export TEST_SESSION_ID="test-session-$$"
OUTPUT=$(./kubetab init --base "$TEST_BASE" --watch off --print json --id-source uuid)
echo "$OUTPUT" | jq .

TAB_CONFIG=$(echo "$OUTPUT" | jq -r .kubeconfig)
TAB_ID=$(echo "$OUTPUT" | jq -r .tab_id)
SESSION_DIR=$(dirname "$TAB_CONFIG")

echo ""
echo "✓ kubetab initialized"
echo "  Tab ID: $TAB_ID"
echo "  Tab config: $TAB_CONFIG"
echo ""

# Verify the tab config was created
if [ -f "$TAB_CONFIG" ]; then
    echo "✓ Tab kubeconfig created successfully"
    echo ""
    echo "Current context in tab config:"
    grep "current-context:" "$TAB_CONFIG"
else
    echo "✗ Tab kubeconfig not found!"
    exit 1
fi

echo ""
echo "=== Simulating namespace change in tab ==="

# Modify the namespace in the tab config to simulate user action
sed -i.bak 's/namespace: default/namespace: my-app/' "$TAB_CONFIG"
echo "Changed namespace to 'my-app' in tab config"
echo ""

# Add a new context to base config
echo "=== Adding new context to base config ==="
cat >> "$TEST_BASE" << 'EOF'
- name: staging
  context:
    cluster: dev-cluster
    user: dev-user
    namespace: default
EOF

echo "Added 'staging' context to base config"
echo ""

echo "=== Performing manual sync using same session ==="
# Re-run init to merge latest base into the same tab config (simulates watcher)
./kubetab init --base "$TEST_BASE" --watch off --print none --id-source uuid >/dev/null

# Check if the namespace change persisted
echo ""
if grep -q "namespace: my-app" "$TAB_CONFIG"; then
    echo "✓ Namespace change persisted in tab config!"
else
    echo "✗ Namespace change was lost!"
    exit 1
fi

# Check if the new context was synced
if grep -q "name: staging" "$TAB_CONFIG"; then
    echo "✓ New staging context synced from base!"
else
    echo "✗ New staging context not found!"
    exit 1
fi

echo ""
echo "Note: In production, the watcher daemon automatically syncs changes"
echo "      from base config while preserving tab-local modifications."

echo ""
echo "=== Cleanup ==="
echo "Removing test files..."
rm -f "$TEST_BASE" "$TAB_CONFIG" "$TAB_CONFIG.bak"

echo ""
echo "✓ All tests passed!"
echo ""
echo "This demonstrates that kubetab:"
echo "  1. Creates isolated tab kubeconfigs"
echo "  2. Syncs new contexts from base"
echo "  3. Preserves tab-local namespace changes"

