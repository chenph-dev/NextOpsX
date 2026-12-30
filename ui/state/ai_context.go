package state

import (
	"fmt"
	"strings"

	"nextopsx/domain/dbexec"
)

// Context limits keep each turn's prompt small: only recent terminal lines,
// a bounded SQL statement and a sample of the latest result rows.
const (
	aiTerminalMaxLines   = 40
	aiTerminalMaxRunes   = 3000
	aiSQLMaxRunes        = 1500
	aiResultMaxRows      = 20
	aiResultRowMaxRunes  = 400
	aiResultColumnMax    = 800
	aiPanelErrorMaxRunes = 500
	aiPanelContextMax    = 4000
)

// aiTerminalContext returns the recent terminal output of the asset: the
// SSH terminal scrollback when one is open, or the WinRM console lines.
func (a *State) aiTerminalContext(hostID string) string {
	if hostID == "" {
		return ""
	}
	if s := a.SessionFor(hostID); s != nil && s.Term != nil {
		if text := tailLines(s.Term.Text(), aiTerminalMaxLines); text != "" {
			return tailRunes(text, aiTerminalMaxRunes)
		}
	}
	if a.WinRM.HostID == hostID && len(a.WinRM.Lines) > 0 {
		lines := make([]string, 0, len(a.WinRM.Lines))
		for _, l := range a.WinRM.Lines {
			switch l.Stream {
			case "cmd":
				lines = append(lines, "PS> "+l.Text)
			case "stderr", "error":
				lines = append(lines, "! "+l.Text)
			default:
				lines = append(lines, l.Text)
			}
		}
		text := tailLines(strings.Join(lines, "\n"), aiTerminalMaxLines)
		return tailRunes(text, aiTerminalMaxRunes)
	}
	return ""
}

// aiPanelContext summarizes the current database workbench state (SQL,
// last error and a sample of the latest result) for the asset's AI turn.
func (a *State) aiPanelContext(hostID string) string {
	if hostID == "" || a.DB.HostID != hostID {
		return ""
	}
	var b strings.Builder
	protocol := a.DB.Protocol
	target := ""
	if n := findTreeNode(a.Roots, hostID); n != nil {
		if n.Protocol != "" {
			protocol = n.Protocol
		}
		if p := n.Params; p != nil {
			if v, ok := p["database"].(string); ok && v != "" {
				target = v
			} else if v, ok := p["filePath"].(string); ok && v != "" {
				target = v
			}
		}
	}
	b.WriteString("数据库面板：\n")
	if protocol != "" {
		fmt.Fprintf(&b, "- 协议：%s\n", protocol)
	}
	if target != "" {
		fmt.Fprintf(&b, "- 目标：%s\n", target)
	}
	if a.DB.Err != "" {
		fmt.Fprintf(&b, "- 面板错误：%s\n", headRunes(oneLine(a.DB.Err), aiPanelErrorMaxRunes))
	}
	tab := a.ActiveDBTab()
	if tab == nil {
		return headRunes(strings.TrimSpace(b.String()), aiPanelContextMax)
	}
	if tab.Kind == DBTabTable && tab.TableName != "" {
		fmt.Fprintf(&b, "- 当前表：%s\n", tab.TableName)
	}
	if tab.Kind == DBTabQuery && tab.Editor != nil {
		if sqlText := strings.TrimSpace(tab.Editor.Buffer.String()); sqlText != "" {
			fmt.Fprintf(&b, "- 当前 SQL：\n%s\n", headRunes(sqlText, aiSQLMaxRunes))
		}
	}
	if tab.Running {
		b.WriteString("- 查询正在执行\n")
	}
	if tab.Err != "" {
		fmt.Fprintf(&b, "- 最近一次错误：%s\n", headRunes(oneLine(tab.Err), aiPanelErrorMaxRunes))
	}
	if tab.Result != nil && !tab.Running {
		fmt.Fprintf(&b, "- 最近一次结果：%d 行，%d 列", len(tab.Result.Rows), len(tab.Result.Columns))
		if tab.DurationMS > 0 {
			fmt.Fprintf(&b, "（%dms）", tab.DurationMS)
		}
		b.WriteString("\n")
		if tab.Result.Truncated {
			b.WriteString("- 结果已按服务端上限截断\n")
		}
		if len(tab.Result.Columns) > 0 {
			fmt.Fprintf(&b, "- 列：%s\n",
				headRunes(strings.Join(tab.Result.Columns, " | "), aiResultColumnMax))
		}
		if rows := len(tab.Result.Rows); rows > 0 && len(tab.Result.Columns) > 0 {
			n := min(rows, aiResultMaxRows)
			fmt.Fprintf(&b, "- 结果样例行（前 %d 行）：\n", n)
			for i := 0; i < n; i++ {
				row := tab.Result.Rows[i]
				cells := make([]string, len(tab.Result.Columns))
				for j := range cells {
					cell := "NULL"
					if j < len(row) && row[j] != nil {
						cell = oneLine(dbexec.CellText(row[j]))
					}
					cells[j] = cell
				}
				fmt.Fprintf(&b, "  %s\n", headRunes(strings.Join(cells, " | "), aiResultRowMaxRunes))
			}
			if rows > n {
				fmt.Fprintf(&b, "  … 其余 %d 行省略\n", rows-n)
			}
		}
	}
	return headRunes(strings.TrimSpace(b.String()), aiPanelContextMax)
}

func oneLine(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.ReplaceAll(s, "\r", " ")
}

// tailLines keeps at most max trailing non-trailing-blank lines, trimming
// trailing spaces on each line.
func tailLines(text string, max int) string {
	text = strings.TrimRight(text, "\r\n")
	if text == "" {
		return ""
	}
	lines := strings.Split(text, "\n")
	clean := lines[:0]
	for _, line := range lines {
		clean = append(clean, strings.TrimRight(line, " \t\r"))
	}
	lines = clean
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		return ""
	}
	if max > 0 && len(lines) > max {
		lines = lines[len(lines)-max:]
	}
	return strings.Join(lines, "\n")
}

func tailRunes(s string, max int) string {
	if max <= 0 {
		return s
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return "…（前文已截断）\n" + string(r[len(r)-max:])
}

func headRunes(s string, max int) string {
	if max <= 0 {
		return s
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…（已截断）"
}
