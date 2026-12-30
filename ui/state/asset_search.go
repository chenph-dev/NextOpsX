package state

import (
	"slices"
	"strings"

	hoststore "nextopsx/store/hosts"
)

// maxRecentAssets keeps the sidebar's recent list short.
const maxRecentAssets = 5

// SetAssetSearch sets the asset tree filter.
func (a *State) SetAssetSearch(q string) { a.Hosts.Search = q }

// ClearAssetSearch clears the asset tree filter.
func (a *State) ClearAssetSearch() { a.Hosts.Search = "" }

// AssetSearchActive reports whether the asset tree is filtered.
func (a *State) AssetSearchActive() bool { return strings.TrimSpace(a.Hosts.Search) != "" }

// FilteredAssetIDs returns the IDs of the tree nodes to show for the current
// search: matching hosts, folders with matching descendants, and a matching
// folder's whole subtree. It returns nil when no search is active.
func (a *State) FilteredAssetIDs() map[string]bool {
	q := strings.ToLower(strings.TrimSpace(a.Hosts.Search))
	if q == "" {
		return nil
	}
	out := map[string]bool{}
	var includeAll func(nodes []hoststore.TreeNode)
	includeAll = func(nodes []hoststore.TreeNode) {
		for i := range nodes {
			out[nodes[i].ID] = true
			includeAll(nodes[i].Children)
		}
	}
	var walk func(nodes []hoststore.TreeNode) bool
	walk = func(nodes []hoststore.TreeNode) bool {
		any := false
		for i := range nodes {
			n := &nodes[i]
			matched := a.assetMatchesSearch(n, q)
			if matched && n.NodeType == "folder" {
				includeAll(n.Children)
			}
			childMatched := walk(n.Children)
			if matched || childMatched {
				out[n.ID] = true
				any = true
			}
		}
		return any
	}
	walk(a.Roots)
	return out
}

func (a *State) assetMatchesSearch(n *hoststore.TreeNode, q string) bool {
	fields := []string{n.Name, n.Addr, n.User, n.Protocol}
	if n.NodeType == "host" {
		fields = append(fields, a.HostProtocolName(n.Protocol))
	}
	for _, f := range fields {
		if f != "" && strings.Contains(strings.ToLower(f), q) {
			return true
		}
	}
	return false
}

// rememberRecentAsset adds a newly selected host to the recent list. An
// asset already in the list keeps its place while selected, so clicking a
// recent row does not move it out from under a double click. It reports
// whether the list changed without persisting; the caller saves once.
func (a *State) rememberRecentAsset(n *hoststore.TreeNode) bool {
	if n == nil || n.NodeType != "host" || n.ID == "" {
		return false
	}
	if slices.Contains(a.recentAssets, n.ID) {
		return false
	}
	a.recentAssets = append([]string{n.ID}, a.recentAssets...)
	if len(a.recentAssets) > maxRecentAssets {
		a.recentAssets = a.recentAssets[:maxRecentAssets]
	}
	return true
}

// touchRecentAsset moves an asset opened for use to the front of the list.
func (a *State) touchRecentAsset(n *hoststore.TreeNode) {
	if n == nil || n.NodeType != "host" || n.ID == "" {
		return
	}
	idx := slices.Index(a.recentAssets, n.ID)
	if idx == 0 {
		return
	}
	if idx > 0 {
		a.recentAssets = slices.Delete(a.recentAssets, idx, idx+1)
	}
	a.recentAssets = append([]string{n.ID}, a.recentAssets...)
	if len(a.recentAssets) > maxRecentAssets {
		a.recentAssets = a.recentAssets[:maxRecentAssets]
	}
	a.saveUIPrefs()
}

// RecentAssets returns the recently used host nodes, most recent first,
// skipping assets that no longer exist.
func (a *State) RecentAssets() []*hoststore.TreeNode {
	if len(a.recentAssets) == 0 {
		return nil
	}
	out := make([]*hoststore.TreeNode, 0, len(a.recentAssets))
	for _, id := range a.recentAssets {
		if n := findTreeNode(a.Roots, id); n != nil && n.NodeType == "host" {
			out = append(out, n)
		}
	}
	return out
}
