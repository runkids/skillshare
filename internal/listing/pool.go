package listing

import (
	"path/filepath"

	"skillshare/internal/config"
	"skillshare/internal/mcp"
)

// Pool is what else fills a target's shared listing limit, such as
// Antigravity's, which its skills share with MCP tools, subagents and
// workflows. Only MCP tool definitions are known: Tokens is what the last
// live check counted for the servers sync gives the target, and Uncounted how
// many of those servers no live check has counted yet.
type Pool struct {
	Tokens    int
	Uncounted int
}

// PoolKey names the place a pool belongs to, as MCP sync groups it: the MCP
// target and the mcp.projects root, "" for the global list.
type PoolKey struct {
	Root   string
	Target string
}

// NeedsPools reports whether any target's Agent shares its listing limit, so
// a caller only plans MCP tool costs when a comparison uses them.
func NeedsPools(targets map[string]config.TargetConfig) bool {
	for name, tc := range targets {
		for _, m := range members(name, tc) {
			if l, ok := config.TargetSkillListing(m.name, m.tc); ok && l.Shared {
				return true
			}
		}
	}
	return false
}

// MCPPools turns MCP tool costs into pools by place. A project's group
// already holds the global servers the Agent keeps on there.
func MCPPools(report *mcp.ToolCostReport) map[PoolKey]Pool {
	if report == nil {
		return nil
	}
	pools := map[PoolKey]Pool{}
	for _, g := range report.Groups {
		k := PoolKey{Target: g.Target}
		if g.Root != "" {
			k.Root = filepath.Clean(g.Root)
		}
		p := pools[k]
		p.Tokens += g.Tokens
		p.Uncounted += len(g.Servers) - g.Measured
		pools[k] = p
	}
	return pools
}

// poolFor finds the pool of a target. A managed project's target, such as
// app@antigravity, takes its tool's group under the project's root, else the
// tool's global group, since the Agent loads its global servers there too.
func poolFor(pools map[PoolKey]Pool, name, root string) Pool {
	if root == "" {
		return pools[PoolKey{Target: name}]
	}
	if _, tool, ok := config.SplitProjectTarget(name); ok {
		name = tool
	}
	if p, ok := pools[PoolKey{Root: filepath.Clean(root), Target: name}]; ok {
		return p
	}
	return pools[PoolKey{Target: name}]
}
