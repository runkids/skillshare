package listing

import (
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

// MCPPools turns MCP tool costs into pools by target name. A global run reads
// the global groups only; a project run reads every group of its project.
func MCPPools(report *mcp.ToolCostReport, project bool) map[string]Pool {
	if report == nil {
		return nil
	}
	pools := map[string]Pool{}
	for _, g := range report.Groups {
		if !project && g.Root != "" {
			continue
		}
		p := pools[g.Target]
		p.Tokens += g.Tokens
		p.Uncounted += len(g.Servers) - g.Measured
		pools[g.Target] = p
	}
	return pools
}
