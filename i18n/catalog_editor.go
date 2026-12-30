package i18n

// Online editor window strings.
var (
	editorZh = map[string]string{
		"editor.windowTitle":           "NextOpsX · 在线编辑器",
		"editor.window.title":          "NextOpsX",
		"editor.empty":                 "在 SFTP 列表中双击文件即可在线编辑",
		"editor.tab.close":             "关闭文件",
		"editor.action.save":           "保存",
		"editor.action.retry":          "重试",
		"editor.loading":               "正在读取文件…",
		"editor.saving":                "保存中…",
		"editor.readOnly":              "只读",
		"editor.status.saved":          "已保存",
		"editor.status.savedAgain":     "已保存，但之后又有新的修改",
		"editor.error.backendNotReady": "后端未就绪",
		"editor.error.read":            "读取文件失败：%s",
		"editor.error.save":            "保存文件失败：%s",
		"editor.error.binary":          "二进制文件不支持在线编辑",
		"editor.error.tooLarge":        "文件超过 2 MB，无法在线编辑",
		"editor.closeTab.title":        "未保存的修改",
		"editor.closeTab.message":      "文件「%s」有未保存的修改，是否保存？",
		"editor.closeTab.cancel":       "取消",
		"editor.closeTab.discard":      "放弃修改",
		"editor.closeTab.save":         "保存并关闭",
		"editor.closeWindow.title":     "有未保存的文件",
		"editor.closeWindow.message":   "有 %d 个文件尚未保存，确定放弃修改并关闭编辑器吗？",
		"editor.closeWindow.cancel":    "取消",
		"editor.closeWindow.discard":   "放弃并关闭",
		"editor.tooltip.dirty":         "有未保存的修改",
	}
	editorEn = map[string]string{
		"editor.windowTitle":           "NextOpsX · Editor",
		"editor.window.title":          "NextOpsX",
		"editor.empty":                 "Double-click a file in the SFTP list to edit it online",
		"editor.tab.close":             "Close file",
		"editor.action.save":           "Save",
		"editor.action.retry":          "Retry",
		"editor.loading":               "Reading file…",
		"editor.saving":                "Saving…",
		"editor.readOnly":              "Read-only",
		"editor.status.saved":          "Saved",
		"editor.status.savedAgain":     "Saved, but there are newer edits",
		"editor.error.backendNotReady": "Backend is not ready",
		"editor.error.read":            "Failed to read file: %s",
		"editor.error.save":            "Failed to save file: %s",
		"editor.error.binary":          "Binary files cannot be edited online",
		"editor.error.tooLarge":        "File is larger than 2 MB and cannot be edited online",
		"editor.closeTab.title":        "Unsaved changes",
		"editor.closeTab.message":      "File \"%s\" has unsaved changes. Save it?",
		"editor.closeTab.cancel":       "Cancel",
		"editor.closeTab.discard":      "Discard",
		"editor.closeTab.save":         "Save and close",
		"editor.closeWindow.title":     "Unsaved files",
		"editor.closeWindow.message":   "%d file(s) have unsaved changes. Discard them and close the editor?",
		"editor.closeWindow.cancel":    "Cancel",
		"editor.closeWindow.discard":   "Discard and close",
		"editor.tooltip.dirty":         "Unsaved changes",
	}
)

func init() {
	add(ZhCN, editorZh)
	add(EnUS, editorEn)
}
