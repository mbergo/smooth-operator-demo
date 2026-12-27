package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

var (
	cAccent = lipgloss.Color("#A78BFA")
	cPink   = lipgloss.Color("#F472B6")
	cTeal   = lipgloss.Color("#2DD4BF")
	cGreen  = lipgloss.Color("#34D399")
	cAmber  = lipgloss.Color("#FBBF24")
	cRed    = lipgloss.Color("#F87171")
	cText   = lipgloss.Color("#E5E7EB")
	cSoft   = lipgloss.Color("#9CA3AF")
	cDim    = lipgloss.Color("#6B7280")
	cLine   = lipgloss.Color("#374151")
	cSelBg  = lipgloss.Color("#1F2937")

	sText   = lipgloss.NewStyle().Foreground(cText)
	sSoft   = lipgloss.NewStyle().Foreground(cSoft)
	sDim    = lipgloss.NewStyle().Foreground(cDim)
	sAccent = lipgloss.NewStyle().Foreground(cAccent)
	sBold   = lipgloss.NewStyle().Foreground(cText).Bold(true)
	sLabel  = lipgloss.NewStyle().Foreground(cDim).Bold(true)
	sKey    = lipgloss.NewStyle().Foreground(cAccent).Bold(true)
	sTitle  = lipgloss.NewStyle().Foreground(cAccent).Bold(true)
)

func stateColor(state string) lipgloss.Color {
	switch state {
	case "Applied", "Completed":
		return cGreen
	case "Proposed":
		return cAmber
	case "Executing", "Processing":
		return cTeal
	case "RolledBack":
		return cPink
	case "Error", "Failed":
		return cRed
	}
	return cDim
}

func stateGlyph(state string, spin string) string {
	switch state {
	case "Applied", "Completed":
		return "●"
	case "Proposed":
		return "◆"
	case "Executing", "Processing", "Pending":
		return spin
	case "RolledBack":
		return "↺"
	case "Error", "Failed":
		return "✖"
	}
	return "·"
}

func badge(state, spin string) string {
	return lipgloss.NewStyle().Foreground(stateColor(state)).Bold(true).Render(stateGlyph(state, spin) + " " + state)
}

// clip cuts text to a box so a long line can never break the layout.
func clip(text string, w, h int) string {
	if w < 1 || h < 1 {
		return ""
	}
	lines := strings.Split(text, "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	cut := lipgloss.NewStyle().MaxWidth(w)
	for i, l := range lines {
		lines[i] = cut.Render(l)
	}
	return strings.Join(lines, "\n")
}

func panel(title, body string, w, h int, border lipgloss.Color) string {
	if w < 6 || h < 3 {
		return ""
	}
	inner, ih := w-4, h-2
	content := clip(sTitle.Render(title)+"\n"+body, inner, ih)
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).BorderForeground(border).
		Padding(0, 1).Width(w - 2).Height(ih).MaxHeight(h).
		Render(content)
}

func age(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

type dims struct {
	leftW, rightW      int
	bodyH              int
	actionsH, workH    int
	detailW, detailH   int
}

func (m model) dims() dims {
	var d dims
	d.leftW = m.w * 36 / 100
	if d.leftW < 34 {
		d.leftW = 34
	}
	if d.leftW > 48 {
		d.leftW = 48
	}
	d.rightW = m.w - d.leftW
	d.bodyH = m.h - 6 // header 2, prompt 3, help 1
	d.workH = 4 + len(m.snap.Workloads)
	if d.workH < 5 {
		d.workH = 5
	}
	if d.workH > d.bodyH/2 {
		d.workH = d.bodyH / 2
	}
	d.actionsH = d.bodyH - d.workH
	d.detailW = d.rightW - 4
	d.detailH = d.bodyH - 3
	return d
}

// layout sizes the widgets and refreshes the right-hand panel.
func (m *model) layout() {
	if m.w == 0 {
		return
	}
	d := m.dims()
	m.input.Width = m.w - 10
	if d.detailW < 1 || d.detailH < 1 {
		return
	}
	m.detail.Width, m.detail.Height = d.detailW, d.detailH
	m.detail.SetContent(m.detailContent(d.detailW))
}

func (m model) View() string {
	if m.w == 0 {
		return ""
	}
	if m.w < 84 || m.h < 22 {
		return lipgloss.Place(m.w, m.h, lipgloss.Center, lipgloss.Center,
			sSoft.Render("Smooth Operator needs a bigger window\n(at least 84 × 22)"))
	}
	d := m.dims()
	left := lipgloss.JoinVertical(lipgloss.Left,
		panel("ACTIONS", m.actionsBody(d.leftW-4, d.actionsH-3), d.leftW, d.actionsH, m.borderFor(modeBrowse)),
		panel("CLUSTER  "+sDim.Render(ns), m.workloadsBody(d.leftW-4), d.leftW, d.workH, cLine),
	)
	right := panel(m.detailTitle(), m.detail.View(), d.rightW, d.bodyH, cLine)
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	return lipgloss.JoinVertical(lipgloss.Left, m.header(), body, m.promptBar(), m.help())
}

func (m model) borderFor(mode int) lipgloss.Color {
	if m.mode == mode {
		return cAccent
	}
	return cLine
}

func (m model) header() string {
	logo := lipgloss.NewStyle().Foreground(cAccent).Bold(true).Render("◆ SMOOTH") +
		lipgloss.NewStyle().Foreground(cPink).Bold(true).Render(" OPERATOR")
	tag := sDim.Render("  say it · review the plan · it ships, or it undoes itself")

	op := sDim.Render("○ operator unknown")
	switch m.snap.Operator {
	case "healthy":
		op = lipgloss.NewStyle().Foreground(cGreen).Render("● operator healthy")
	case "starting":
		op = lipgloss.NewStyle().Foreground(cAmber).Render(m.spin.View() + " operator starting")
	}
	if !m.loaded {
		op = sSoft.Render(m.spin.View() + " connecting")
	} else if m.snap.Err != nil {
		op = lipgloss.NewStyle().Foreground(cRed).Render("✖ cluster unreachable")
	}
	right := op + sDim.Render("   "+time.Now().Format("15:04:05"))

	gap := m.w - lipgloss.Width(logo) - lipgloss.Width(tag) - lipgloss.Width(right) - 2
	if gap < 1 {
		tag = ""
		gap = m.w - lipgloss.Width(logo) - lipgloss.Width(right) - 2
		if gap < 1 {
			gap = 1
		}
	}
	line := " " + logo + tag + strings.Repeat(" ", gap) + right
	rule := lipgloss.NewStyle().Foreground(cLine).Render(strings.Repeat("─", m.w))
	return line + "\n" + rule
}

func (m model) actionsBody(w, h int) string {
	if m.loaded && m.snap.Err != nil {
		return lipgloss.NewStyle().Foreground(cRed).Render("cannot read the cluster") + "\n" + sDim.Render(m.snap.Err.Error())
	}
	if len(m.items) == 0 {
		if !m.loaded {
			return sDim.Render("loading…")
		}
		return sSoft.Render("nothing yet") + "\n\n" +
			sKey.Render("n") + sDim.Render("  start from a preset") + "\n" +
			sKey.Render("/") + sDim.Render("  ask in plain language")
	}
	// keep the selection in view
	start := 0
	if m.sel >= h {
		start = m.sel - h + 1
	}
	var rows []string
	for i := start; i < len(m.items) && len(rows) < h; i++ {
		it := m.items[i]
		glyph := lipgloss.NewStyle().Foreground(stateColor(it.State)).Render(stateGlyph(it.State, m.spin.View()))
		name := it.Name
		if it.IsSession {
			name = "✎ " + name
		}
		ageTxt := age(it.Created)
		nameW := w - 4 - len(ageTxt) - 1
		if nameW < 6 {
			nameW = 6
		}
		if lipgloss.Width(name) > nameW {
			name = name[:nameW-1] + "…"
		}
		pad := nameW - lipgloss.Width(name)
		if pad < 0 {
			pad = 0
		}
		if i == m.sel {
			row := lipgloss.NewStyle().Foreground(cAccent).Render("▌") + " " + glyph + " " +
				sBold.Render(name) + strings.Repeat(" ", pad) + " " + sSoft.Render(ageTxt)
			rows = append(rows, lipgloss.NewStyle().Background(cSelBg).Width(w).MaxWidth(w).Render(row))
		} else {
			rows = append(rows, "  "+glyph+" "+sText.Render(name)+strings.Repeat(" ", pad)+" "+sDim.Render(ageTxt))
		}
	}
	return strings.Join(rows, "\n")
}

func (m model) workloadsBody(w int) string {
	if len(m.snap.Workloads) == 0 {
		return sDim.Render("no workloads")
	}
	var rows []string
	for _, wl := range m.snap.Workloads {
		dot := lipgloss.NewStyle().Foreground(cGreen).Render("●")
		if !wl.OK {
			dot = lipgloss.NewStyle().Foreground(cAmber).Render("◐")
		}
		kind := sDim.Render(fmt.Sprintf("%-10s", strings.ToLower(wl.Kind)))
		rows = append(rows, dot+" "+kind+" "+sText.Render(wl.Name)+"  "+sSoft.Render(wl.Detail))
	}
	return strings.Join(rows, "\n")
}

func (m model) detailTitle() string {
	if m.mode == modePreset {
		return "NEW ACTION"
	}
	if it := m.selected(); it != nil {
		if it.IsSession {
			return "REQUEST  " + sDim.Render(it.Name)
		}
		return "ACTION  " + sDim.Render(it.Name)
	}
	return "WELCOME"
}

func (m model) detailContent(w int) string {
	if m.mode == modePreset {
		return m.presetMenu(w)
	}
	it := m.selected()
	if it == nil {
		return welcome(w)
	}
	if it.IsSession {
		return m.sessionDetail(*it, w)
	}
	return m.actionDetail(*it, w)
}

func welcome(w int) string {
	wrap := lipgloss.NewStyle().Width(w).Foreground(cSoft)
	return strings.Join([]string{
		"",
		sBold.Render("This is a live Kubernetes cluster with Smooth Operator in it."),
		"",
		wrap.Render("You describe a change. The operator writes a plan and waits. When you approve, it applies the plan, watches the rollout, and undoes it if the rollout breaks. Every run is recorded in a bucket, and a working change becomes a Helm chart."),
		"",
		sKey.Render("  n") + sText.Render("  start from a preset") + sDim.Render("   safe, ready-made changes"),
		sKey.Render("  /") + sText.Render("  ask in plain language") + sDim.Render(" the operator plans it for you"),
		"",
		sDim.Render("Everything here happens in the namespace " + ns + "."),
	}, "\n")
}

func section(name string) string { return "\n" + sLabel.Render(name) }

func (m model) timeline(a *smoothAction, state string) string {
	final := "Applied"
	switch state {
	case "RolledBack", "Error":
		final = state
	}
	terminal := state == "Applied" || state == "RolledBack" || state == "Error"
	approved := a.Spec.Approval.ApprovedBy != "" || !a.Spec.Approval.Required || state == "Executing" || terminal
	reached := map[string]bool{
		"Proposed":  true,
		"Approved":  approved,
		"Executing": state == "Executing" || terminal,
		final:       terminal,
	}
	var parts []string
	for _, st := range []string{"Proposed", "Approved", "Executing", final} {
		switch {
		case st == "Executing" && state == "Executing":
			parts = append(parts, lipgloss.NewStyle().Foreground(cTeal).Bold(true).Render(m.spin.View()+" Executing"))
		case reached[st]:
			c := cGreen
			if st == final && final != "Applied" {
				c = stateColor(final)
			}
			parts = append(parts, lipgloss.NewStyle().Foreground(c).Render("● "+st))
		default:
			parts = append(parts, sDim.Render("○ "+st))
		}
	}
	return strings.Join(parts, sDim.Render(" ─── "))
}

var yamlKey = regexp.MustCompile(`^(\s*(?:- )?)([A-Za-z0-9_./-]+)(:)(.*)$`)

func colorYAML(src string) string {
	var out []string
	for _, line := range strings.Split(strings.TrimRight(src, "\n"), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			out = append(out, sDim.Render(line))
			continue
		}
		if g := yamlKey.FindStringSubmatch(line); g != nil {
			out = append(out, sDim.Render(g[1])+lipgloss.NewStyle().Foreground(cTeal).Render(g[2])+sDim.Render(g[3])+sText.Render(g[4]))
			continue
		}
		out = append(out, sText.Render(line))
	}
	bar := lipgloss.NewStyle().Foreground(cLine).Render("│ ")
	for i := range out {
		out[i] = bar + out[i]
	}
	return strings.Join(out, "\n")
}

func (m model) actionDetail(it item, w int) string {
	a := it.Action
	wrap := lipgloss.NewStyle().Width(w)
	var b []string

	meta := "mode " + a.Spec.Mode
	if a.Spec.Approval.Required {
		meta += " · approval required"
	} else {
		meta += " · no approval needed"
	}
	if a.Spec.Approval.ApprovedBy != "" {
		meta += " · approved by " + a.Spec.Approval.ApprovedBy
	}
	b = append(b, badge(it.State, m.spin.View())+sDim.Render("   "+meta), "", m.timeline(a, it.State))

	switch it.State {
	case "Proposed":
		b = append(b, "", lipgloss.NewStyle().Foreground(cAmber).Render("Nothing has changed yet. ")+sText.Render("Read the plan below, then press ")+sKey.Render("a")+sText.Render(" to approve."))
	case "Executing":
		b = append(b, "", sSoft.Render("Applying and watching the rollout. A rollout has 5 minutes to become healthy."))
	case "RolledBack":
		b = append(b, "", lipgloss.NewStyle().Foreground(cPink).Render("The rollout failed, so every change of this action was undone."))
	}

	if len(a.Status.Errors) > 0 {
		b = append(b, section("WHAT WENT WRONG"))
		for _, e := range a.Status.Errors {
			b = append(b, lipgloss.NewStyle().Foreground(cRed).Width(w).Render("✖ "+e))
		}
	}

	if len(a.Spec.InferredNeeds) > 0 {
		b = append(b, section("WHY"))
		for _, n := range a.Spec.InferredNeeds {
			line := "• " + n.Reason
			if n.Type != "" {
				line = "• " + n.Type + ": " + n.Reason
			}
			b = append(b, wrap.Foreground(cText).Render(line))
		}
	}

	b = append(b, section(fmt.Sprintf("PLAN  %d manifest(s)", len(a.Spec.Patches))))
	for _, p := range a.Spec.Patches {
		b = append(b, sAccent.Render("▸ "+p.Kind), colorYAML(p.YAML), "")
	}

	var record []string
	if bucket != "" && (it.State == "Applied" || it.State == "RolledBack") {
		record = append(record, sDim.Render("bucket  ")+sText.Render(fmt.Sprintf("%s/%s/%s/v1/", bucket, ns, it.Name)))
	}
	if a.Status.Git.Branch != "" {
		record = append(record, sDim.Render("chart   ")+sText.Render("branch "+a.Status.Git.Branch))
	}
	if a.Status.Git.PRURL != "" {
		record = append(record, sDim.Render("pull    ")+sText.Render(a.Status.Git.PRURL))
	}
	if len(record) > 0 {
		b = append(b, sLabel.Render("RECORD"))
		b = append(b, record...)
		b = append(b, "")
	}

	b = append(b, sLabel.Render("EVENTS"))
	n := 0
	for _, e := range m.snap.Events {
		if e.InvolvedObject.Kind != "SmoothAction" || e.InvolvedObject.Name != it.Name {
			continue
		}
		n++
		c := cSoft
		if e.Type == "Warning" {
			c = cAmber
		}
		head := sDim.Render(e.when().Local().Format("15:04:05")+"  ") + lipgloss.NewStyle().Foreground(c).Bold(true).Render(fmt.Sprintf("%-11s", e.Reason))
		b = append(b, head+" "+sText.Render(e.Message))
	}
	if n == 0 {
		b = append(b, sDim.Render("no events yet"))
	}
	return strings.Join(b, "\n")
}

func (m model) sessionDetail(it item, w int) string {
	s := it.Session
	wrap := lipgloss.NewStyle().Width(w)
	b := []string{
		badge(it.State, m.spin.View()),
		section("YOU ASKED"),
		wrap.Foreground(cText).Render("“" + s.Spec.Prompt + "”"),
		"",
	}
	switch it.State {
	case "Completed":
		b = append(b, sSoft.Render("The operator finished reading the cluster but did not write a plan for this request."))
	case "Failed", "Error":
		b = append(b, lipgloss.NewStyle().Foreground(cRed).Render("The operator could not plan this request."))
	default:
		b = append(b, sSoft.Render(m.spin.View()+" reading the cluster and the repository, then asking the model for a plan…"))
	}
	if s.Status.Reason != "" {
		b = append(b, "", wrap.Foreground(cSoft).Render(s.Status.Reason))
	}
	return strings.Join(b, "\n")
}

func (m model) presetMenu(w int) string {
	b := []string{sSoft.Render("Pick a change. It becomes a plan that waits for your approval."), ""}
	for i, p := range presets {
		num := fmt.Sprintf("%d", i+1)
		desc := lipgloss.NewStyle().Width(w - 6).Foreground(cSoft).Render(p.Desc)
		desc = strings.ReplaceAll(desc, "\n", "\n      ")
		if i == m.presetSel {
			b = append(b, lipgloss.NewStyle().Foreground(cAccent).Render("▌ ")+sKey.Render(num)+"  "+sBold.Render(p.Title))
		} else {
			b = append(b, "  "+sDim.Render(num)+"  "+sText.Render(p.Title))
		}
		b = append(b, "      "+desc, "")
	}
	b = append(b, sDim.Render("enter to create · esc to go back"))
	return strings.Join(b, "\n")
}

func (m model) promptBar() string {
	border := cLine
	var content string
	if m.mode == modeAsk {
		border = cAccent
		content = sAccent.Render("❯ ") + m.input.View()
	} else if m.toast != "" && time.Since(m.toastAt) < 8*time.Second {
		c := cGreen
		mark := "✓ "
		if m.toastErr {
			c, mark = cRed, "✖ "
		}
		content = lipgloss.NewStyle().Foreground(c).Render(mark) + sText.Render(m.toast)
	} else {
		content = sDim.Render("❯ press / and say what you want, for example: scale web to 3 replicas")
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).BorderForeground(border).
		Padding(0, 1).Width(m.w - 2).MaxHeight(3).
		Render(clip(content, m.w-4, 1))
}

func (m model) help() string {
	type kv struct{ k, v string }
	var keys []kv
	switch m.mode {
	case modeAsk:
		keys = []kv{{"enter", "send"}, {"esc", "cancel"}}
	case modePreset:
		keys = []kv{{"↑↓", "choose"}, {"enter", "create"}, {"esc", "back"}}
	default:
		keys = []kv{{"n", "new from preset"}, {"/", "ask"}, {"a", "approve"}, {"d", "remove"}, {"↑↓", "select"}, {"pgup/pgdn", "scroll"}, {"q", "quit"}}
	}
	var parts []string
	for _, x := range keys {
		parts = append(parts, sKey.Render(x.k)+" "+sDim.Render(x.v))
	}
	return clip(" "+strings.Join(parts, sDim.Render("  ·  ")), m.w, 1)
}
