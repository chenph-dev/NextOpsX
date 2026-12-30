package ai

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"nextopsx/i18n"
	"nextopsx/ui/state"
	"nextopsx/ui/theme"
)

func aiApprovalLabel(status string, t *ui.Theme) (string, ui.Color) {
	switch status {
	case state.AIStatusApproved:
		return i18n.T("ai.status.approved"), t.Success
	case state.AIStatusRejected:
		return i18n.T("ai.status.rejected"), t.Danger
	case state.AIStatusAuto:
		return i18n.T("ai.status.auto"), t.Accent
	case state.AIStatusPlan:
		return i18n.T("ai.status.plan"), t.Accent
	default:
		return i18n.T("ai.status.pending"), t.Warning
	}
}

// commandCard renders one command proposal. history cards only replay the
// persisted approval result; live cards offer edit, approve and reject.
func commandCard(c *ui.Context, a *state.State, cmd *state.CommandSuggestion,
	draft, status string, history bool, t *ui.Theme) {
	highRisk := cmd.AssessedRisk == "high" || cmd.Risk == "high"
	border := t.Border
	if highRisk {
		border = t.Danger
	}
	display := draft
	if display == "" {
		display = cmd.Command
	}

	ui.Column(c).Border(1, border).Radius(6).Padding(8, 10).Gap(6).
		Background(t.Surface).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			label, color := aiApprovalLabel(status, t)
			ui.Text(c, label).FontSize(theme.TextBodySmall()).TextColor(color)
			why := cmd.Why
			if why == "" {
				why = "—"
			}
			ui.Text(c, i18n.Tf("ai.command.why", why)).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted).SingleLine()
			ui.Spacer(c)
			if highRisk {
				ui.Text(c, i18n.T("ai.command.highRisk")).FontSize(theme.TextBodySmall()).TextColor(t.Danger)
			}
		})

		if !history && a.AI.CommandEditing {
			c.Key("ai-command-draft")
			ui.TextArea(c, &a.AI.CommandDraft).Lines(1, 5).Font("monospace").
				FontSize(theme.TextBodySmall())
		} else {
			ui.Text(c, "$ "+display).Font("monospace").FontSize(theme.TextBodySmall()).Wrap()
		}

		if history || status != state.AIStatusPending {
			return
		}
		if a.AI.CommandConfirm {
			ui.Text(c, i18n.T("ai.command.confirmHint")).
				FontSize(theme.TextBodySmall()).TextColor(t.Danger)
		}
		ui.Row(c).Justify(ui.End).Gap(6).Children(func() {
			editLabel := i18n.T("ai.command.edit")
			if a.AI.CommandEditing {
				editLabel = i18n.T("ai.command.done")
			}
			ui.Button(c, editLabel).FontSize(theme.TextBodySmall()).OnClick(func() {
				a.AI.CommandEditing = !a.AI.CommandEditing
				a.AI.CommandConfirm = false
			})
			ui.Button(c, i18n.T("ai.command.reject")).FontSize(theme.TextBodySmall()).OnClick(func() {
				a.RejectAICommand()
			})
			approveLabel := i18n.T("ai.command.approve")
			if highRisk && a.AI.CommandConfirm {
				approveLabel = i18n.T("ai.command.approveAgain")
			}
			ui.PrimaryButton(c, approveLabel).FontSize(theme.TextBodySmall()).OnClick(func() {
				if highRisk && !a.AI.CommandConfirm {
					a.AI.CommandConfirm = true
					return
				}
				a.AI.CommandConfirm = false
				a.ApproveAICommand()
			})
		})
	})
}

// planCard renders an execution plan for approval (live) or replay (history).
func planCard(c *ui.Context, a *state.State, plan *state.PlanSuggestion, status string, history bool, t *ui.Theme) {
	ui.Column(c).Border(1, t.Accent).Radius(6).Padding(8, 10).Gap(6).
		Background(t.Surface).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, i18n.T("ai.plan.title")).FontSize(theme.TextBody()).Bold()
			label, color := aiApprovalLabel(status, t)
			ui.Text(c, label).FontSize(theme.TextBodySmall()).TextColor(color)
		})
		if plan.Goal != "" {
			ui.Text(c, i18n.Tf("ai.plan.goal", plan.Goal)).FontSize(theme.TextBody()).TextColor(t.TextMuted).Wrap()
		}
		for i, step := range plan.Steps {
			ui.Text(c, fmt.Sprintf("%d. %s", i+1, step)).FontSize(theme.TextBody()).Wrap()
		}
		if !history && status == state.AIStatusPending {
			ui.Text(c, i18n.T("ai.plan.autoHint")).FontSize(theme.TextBodySmall()).
				TextColor(t.TextMuted).Wrap()
		}
		if history || status != state.AIStatusPending {
			return
		}
		ui.Row(c).Justify(ui.End).Gap(6).Children(func() {
			ui.Button(c, i18n.T("ai.command.reject")).FontSize(theme.TextBodySmall()).OnClick(a.RejectAIPlan)
			ui.PrimaryButton(c, i18n.T("ai.plan.approve")).FontSize(theme.TextBodySmall()).OnClick(a.ApproveAIPlan)
		})
	})
}
