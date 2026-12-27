package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

var (
	ns         = env("SMOOTH_NAMESPACE", "smooth-demo")
	operatorNS = env("SMOOTH_OPERATOR_NAMESPACE", "smooth-operator-system")
	kubectlBin = env("KUBECTL", "kubectl")
	userName   = env("SMOOTH_USER", "demo@smooth-operator")
	bucket     = os.Getenv("SMOOTH_BUCKET")
	gitRepo    = env("SMOOTH_GIT_REPO", "https://github.com/mbergo/smooth-operator-demo")
)

type meta struct {
	Name              string    `json:"name"`
	CreationTimestamp time.Time `json:"creationTimestamp"`
}

type smoothAction struct {
	Metadata meta `json:"metadata"`
	Spec     struct {
		ChatRef string `json:"chatRef"`
		Mode    string `json:"mode"`
		Patches []struct {
			Kind string `json:"kind"`
			YAML string `json:"yaml"`
		} `json:"patches"`
		Approval struct {
			Required   bool   `json:"required"`
			ApprovedBy string `json:"approvedBy"`
		} `json:"approval"`
		InferredNeeds []struct {
			Type     string `json:"type"`
			Reason   string `json:"reason"`
			Priority string `json:"priority"`
		} `json:"inferredNeeds"`
	} `json:"spec"`
	Status struct {
		State     string   `json:"state"`
		Errors    []string `json:"errors"`
		AppliedAt string   `json:"appliedAt"`
		Git       struct {
			Commit string `json:"commit"`
			Branch string `json:"branch"`
			PRURL  string `json:"prURL"`
		} `json:"git"`
	} `json:"status"`
}

type chatSession struct {
	Metadata meta `json:"metadata"`
	Spec     struct {
		Prompt string `json:"prompt"`
		User   string `json:"user"`
	} `json:"spec"`
	Status struct {
		State  string `json:"state"`
		Reason string `json:"reason"`
	} `json:"status"`
}

type event struct {
	InvolvedObject struct {
		Kind string `json:"kind"`
		Name string `json:"name"`
	} `json:"involvedObject"`
	Reason        string `json:"reason"`
	Message       string `json:"message"`
	Type          string `json:"type"`
	LastTimestamp string `json:"lastTimestamp"`
	EventTime     string `json:"eventTime"`
	Metadata      meta   `json:"metadata"`
}

func (e event) when() time.Time {
	for _, s := range []string{e.LastTimestamp, e.EventTime} {
		if s == "" {
			continue
		}
		if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
			return t
		}
	}
	return e.Metadata.CreationTimestamp
}

type workload struct {
	Kind   string
	Name   string
	Detail string
	OK     bool
}

type snapshot struct {
	Actions   []smoothAction
	Sessions  []chatSession
	Events    []event
	Workloads []workload
	Operator  string // healthy, starting, unknown
	Err       error
	At        time.Time
}

func kubectl(stdin string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, kubectlBin, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = err.Error()
		}
		if i := strings.IndexByte(msg, '\n'); i > 0 {
			msg = msg[:i]
		}
		return nil, fmt.Errorf("%s", msg)
	}
	return out.Bytes(), nil
}

func list[T any](resource string) ([]T, error) {
	b, err := kubectl("", "-n", ns, "get", resource, "-o", "json")
	if err != nil {
		return nil, err
	}
	var l struct {
		Items []T `json:"items"`
	}
	if err := json.Unmarshal(b, &l); err != nil {
		return nil, err
	}
	return l.Items, nil
}

func fetch() tea.Msg {
	s := snapshot{At: time.Now(), Operator: "unknown"}
	var err error
	if s.Actions, err = list[smoothAction]("smoothactions.smoothoperator.io"); err != nil {
		s.Err = err
		return s
	}
	s.Sessions, _ = list[chatSession]("chatsessions.smoothoperator.io")
	s.Events, _ = list[event]("events")
	sort.Slice(s.Events, func(i, j int) bool { return s.Events[i].when().Before(s.Events[j].when()) })
	s.Workloads = fetchWorkloads()

	if b, err := kubectl("", "-n", operatorNS, "get", "deployment", "smooth-operator-controller-manager", "-o", "json"); err == nil {
		var d struct {
			Status struct {
				ReadyReplicas int `json:"readyReplicas"`
			} `json:"status"`
		}
		if json.Unmarshal(b, &d) == nil {
			if d.Status.ReadyReplicas > 0 {
				s.Operator = "healthy"
			} else {
				s.Operator = "starting"
			}
		}
	}
	return s
}

func fetchWorkloads() []workload {
	items, err := list[json.RawMessage]("deployments,services,horizontalpodautoscalers")
	if err != nil {
		return nil
	}
	var out []workload
	for _, raw := range items {
		var o struct {
			Kind     string `json:"kind"`
			Metadata meta   `json:"metadata"`
			Spec     struct {
				Replicas    int `json:"replicas"`
				MinReplicas int `json:"minReplicas"`
				MaxReplicas int `json:"maxReplicas"`
				Ports       []struct {
					Port       int             `json:"port"`
					TargetPort json.RawMessage `json:"targetPort"`
				} `json:"ports"`
				Template struct {
					Spec struct {
						Containers []struct {
							Image string `json:"image"`
						} `json:"containers"`
					} `json:"spec"`
				} `json:"template"`
			} `json:"spec"`
			Status struct {
				ReadyReplicas   int `json:"readyReplicas"`
				CurrentReplicas int `json:"currentReplicas"`
			} `json:"status"`
		}
		if json.Unmarshal(raw, &o) != nil {
			continue
		}
		w := workload{Kind: o.Kind, Name: o.Metadata.Name, OK: true}
		switch o.Kind {
		case "Deployment":
			img := ""
			if c := o.Spec.Template.Spec.Containers; len(c) > 0 {
				img = c[0].Image
				if i := strings.LastIndex(img, "/"); i >= 0 {
					img = img[i+1:]
				}
			}
			w.Detail = fmt.Sprintf("%d/%d ready  %s", o.Status.ReadyReplicas, o.Spec.Replicas, img)
			w.OK = o.Status.ReadyReplicas >= o.Spec.Replicas && o.Spec.Replicas > 0
		case "Service":
			if len(o.Spec.Ports) > 0 {
				w.Detail = fmt.Sprintf("port %d → %s", o.Spec.Ports[0].Port, strings.Trim(string(o.Spec.Ports[0].TargetPort), `"`))
			}
		case "HorizontalPodAutoscaler":
			w.Kind = "Autoscaler"
			w.Detail = fmt.Sprintf("%d to %d replicas, now %d", o.Spec.MinReplicas, o.Spec.MaxReplicas, o.Status.CurrentReplicas)
		}
		out = append(out, w)
	}
	order := map[string]int{"Deployment": 0, "Service": 1, "Autoscaler": 2}
	sort.SliceStable(out, func(i, j int) bool {
		if order[out[i].Kind] != order[out[j].Kind] {
			return order[out[i].Kind] < order[out[j].Kind]
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func sortItems(items []item) {
	sort.SliceStable(items, func(i, j int) bool { return items[i].Created.After(items[j].Created) })
}

const letters = "abcdefghijklmnopqrstuvwxyz0123456789"

func suffix() string {
	b := make([]byte, 4)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func applyJSON(obj any) error {
	b, err := json.Marshal(obj)
	if err != nil {
		return err
	}
	_, err = kubectl(string(b), "-n", ns, "apply", "-f", "-")
	return err
}

func runPreset(p preset) tea.Cmd {
	return func() tea.Msg {
		name := p.Slug + "-" + suffix()
		var patches []map[string]string
		for _, pt := range p.Patches {
			patches = append(patches, map[string]string{"kind": pt.Kind, "yaml": pt.YAML})
		}
		obj := map[string]any{
			"apiVersion": "smoothoperator.io/v1",
			"kind":       "SmoothAction",
			"metadata":   map[string]any{"name": name, "namespace": ns},
			"spec": map[string]any{
				"chatRef":  name,
				"mode":     "suggest",
				"approval": map[string]any{"required": true},
				"patches":  patches,
			},
		}
		if err := applyJSON(obj); err != nil {
			return doneMsg{err: err}
		}
		return doneMsg{text: "created " + name + ": review the plan, then press a to approve", select_: name}
	}
}

func ask(prompt string) tea.Cmd {
	return func() tea.Msg {
		name := "ask-" + suffix()
		obj := map[string]any{
			"apiVersion": "smoothoperator.io/v1",
			"kind":       "ChatSession",
			"metadata":   map[string]any{"name": name, "namespace": ns},
			"spec": map[string]any{
				"user":            userName,
				"targetNamespace": ns,
				"prompt":          prompt,
				"metadata":        map[string]any{"gitRepo": gitRepo, "gitPath": "."},
				"preferAuto":      false,
				"createdByUI":     true,
			},
		}
		if err := applyJSON(obj); err != nil {
			return doneMsg{err: err}
		}
		return doneMsg{text: "asked: the operator is reading the cluster and writing a plan", select_: name}
	}
}

func approve(name string) tea.Cmd {
	return func() tea.Msg {
		patch := fmt.Sprintf(`{"spec":{"approval":{"approvedBy":%q}}}`, userName)
		if _, err := kubectl("", "-n", ns, "patch", "smoothaction", name, "--type", "merge", "-p", patch); err != nil {
			return doneMsg{err: err}
		}
		return doneMsg{text: "approved " + name}
	}
}

func remove(it item) tea.Cmd {
	return func() tea.Msg {
		kind := "smoothaction"
		if it.IsSession {
			kind = "chatsession"
		}
		if _, err := kubectl("", "-n", ns, "delete", kind, it.Name, "--wait=false"); err != nil {
			return doneMsg{err: err}
		}
		return doneMsg{text: "removed " + it.Name + " (what it applied stays in the cluster)"}
	}
}
