package main

import "fmt"

type presetPatch struct{ Kind, YAML string }

type preset struct {
	Slug, Title, Desc string
	Patches           []presetPatch
}

// webDeployment is the demo workload, written out in full: an action carries whole manifests.
func webDeployment(replicas int, image string) string {
	return fmt.Sprintf(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  namespace: %s
  labels: {app: web}
spec:
  replicas: %d
  selector:
    matchLabels: {app: web}
  template:
    metadata:
      labels: {app: web}
    spec:
      securityContext:
        runAsNonRoot: true
        seccompProfile: {type: RuntimeDefault}
      containers:
      - name: web
        image: %s
        ports:
        - containerPort: 8080
        securityContext:
          allowPrivilegeEscalation: false
          capabilities: {drop: [ALL]}
        resources:
          requests: {cpu: 20m, memory: 32Mi}
          limits: {cpu: 100m, memory: 96Mi}
        readinessProbe:
          httpGet: {path: /, port: 8080}
          periodSeconds: 5
        livenessProbe:
          httpGet: {path: /, port: 8080}
          periodSeconds: 10
`, ns, replicas, image)
}

const goodImage = "nginxinc/nginx-unprivileged:1.27-alpine"

var presets = []preset{
	{
		Slug:  "expose-web",
		Title: "Expose web inside the cluster",
		Desc:  "Adds a Service on port 80 in front of the web pods.",
		Patches: []presetPatch{{Kind: "Service", YAML: fmt.Sprintf(`apiVersion: v1
kind: Service
metadata:
  name: web
  namespace: %s
spec:
  selector: {app: web}
  ports:
  - port: 80
    targetPort: 8080
`, ns)}},
	},
	{
		Slug:    "scale-web",
		Title:   "Scale web to 3 replicas",
		Desc:    "Changes the Deployment from 1 pod to 3 and waits for all of them to be ready.",
		Patches: []presetPatch{{Kind: "Deployment", YAML: webDeployment(3, goodImage)}},
	},
	{
		Slug:  "autoscale-web",
		Title: "Add autoscaling, 2 to 6 replicas",
		Desc:  "Adds a HorizontalPodAutoscaler that follows CPU use.",
		Patches: []presetPatch{{Kind: "HorizontalPodAutoscaler", YAML: fmt.Sprintf(`apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: web
  namespace: %s
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: web
  minReplicas: 2
  maxReplicas: 6
  metrics:
  - type: Resource
    resource:
      name: cpu
      target: {type: Utilization, averageUtilization: 70}
`, ns)}},
	},
	{
		Slug:    "break-web",
		Title:   "Break it on purpose",
		Desc:    "Rolls out an image that does not exist. The rollout fails and the operator puts the old version back. Takes up to 5 minutes.",
		Patches: []presetPatch{{Kind: "Deployment", YAML: webDeployment(1, "nginxinc/nginx-unprivileged:this-tag-does-not-exist")}},
	},
}
