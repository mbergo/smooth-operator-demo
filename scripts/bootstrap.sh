#!/bin/sh
# Runs inside the bootstrap container: point kubectl at the k3s container and apply ./cluster.
set -eu
mkdir -p /work
sed 's#https://127.0.0.1:6443#https://k3s:6443#' /kubeconfig/kubeconfig.yaml > "$KUBECONFIG"

echo "waiting for the node"
kubectl wait --for=condition=Ready node --all --timeout=180s

command -v git >/dev/null || apk add --no-cache git >/dev/null

kubectl create namespace smooth-operator-system --dry-run=client -o yaml | kubectl apply -f -
# Operator settings come from operator.env on the host; the file never enters the repository.
kubectl -n smooth-operator-system create secret generic smooth-operator-env \
  --from-env-file=/secrets/operator.env --dry-run=client -o yaml | kubectl apply -f -

# The demo namespace first: the operator's write access is bound inside it.
kubectl apply -f /cluster/demo/namespace.yaml
kubectl apply -k /cluster/operator
# The cluster-wide binding from an earlier run, if any.
kubectl delete clusterrolebinding smooth-operator-manager-rolebinding --ignore-not-found
kubectl -n smooth-operator-system rollout restart deploy/smooth-operator-controller-manager
kubectl -n smooth-operator-system rollout status deploy/smooth-operator-controller-manager --timeout=180s
kubectl apply -k /cluster/demo
kubectl -n smooth-demo rollout status deploy/web --timeout=180s
kubectl apply -f /cluster/console/console.yaml

# A kubeconfig for the public terminal that carries only the console account.
TOKEN=$(kubectl -n smooth-demo create token console --duration=8760h)
CA=$(kubectl config view --raw -o jsonpath='{.clusters[0].cluster.certificate-authority-data}')
cat > /console-kube/config <<EOF
apiVersion: v1
kind: Config
clusters: [{name: demo, cluster: {server: "https://k3s:6443", certificate-authority-data: "$CA"}}]
users: [{name: console, user: {token: "$TOKEN"}}]
contexts: [{name: demo, context: {cluster: demo, user: console, namespace: smooth-demo}}]
current-context: demo
EOF
chmod 644 /console-kube/config
echo "cluster ready"
