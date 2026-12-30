package skillserve

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Tools for clients without the Skills extension, which is most of them: the
// model lists and reads skills itself. Content read this way is ordinary text,
// not a loaded skill, so the client's own skill approval does not apply.
// A client that declares the extension sees no tools and loads skills natively.

// listLimit caps one list_skills answer so a large catalog does not flood the
// model's context; the query narrows it and limit/offset page through matches.
const listLimit = 200

type listToolInput struct {
	Query  string `json:"query,omitempty" jsonschema:"Only skills whose name or description contains this text, ignoring case"`
	Group  string `json:"group,omitempty" jsonschema:"Only skills in this group/namespace, or with this skill:// URI prefix"`
	Limit  int    `json:"limit,omitempty" jsonschema:"Maximum skills to return (default 200)"`
	Offset int    `json:"offset,omitempty" jsonschema:"Number of matching skills to skip (default 0)"`
}

type readToolInput struct {
	URI string `json:"uri" jsonschema:"A skill:// URI from list_skills, or one of the files read_skill lists for a skill"`
}

// readOnly marks both tools so clients that gate mutating tools behind approval
// call them without asking.
var readOnly = &mcp.ToolAnnotations{ReadOnlyHint: true}

func (s *service) addTools(srv *mcp.Server) {
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "list_skills",
		Description: "List the available skills: name, when to use it, and its URI. Filter with query or group; limit/offset page results and the total count is always included. Read a skill with read_skill before following it.",
		Annotations: readOnly,
	}, s.listTool)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "read_skill",
		Description: "Read a skill's SKILL.md, or one of its other files, by skill:// URI. Reading SKILL.md also lists the skill's other files.",
		Annotations: readOnly,
	}, s.readTool)
	srv.AddReceivingMiddleware(hideToolsFromNativeClients)
}

// hideToolsFromNativeClients leaves a client that declares the Skills
// extension without the reading tools, so it does not see each skill twice.
// The edit tools stay: the extension has no way to write.
func hideToolsFromNativeClients(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		res, err := next(ctx, method, req)
		if r, ok := req.(*mcp.ListToolsRequest); ok && err == nil {
			if caps := r.ClientCapabilities(); caps != nil {
				if _, native := caps.Extensions[extensionID]; native {
					list := res.(*mcp.ListToolsResult)
					list.Tools = slices.DeleteFunc(slices.Clone(list.Tools), func(t *mcp.Tool) bool {
						return t.Name == "list_skills" || t.Name == "read_skill"
					})
				}
			}
		}
		return res, err
	}
}

func textResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}

func (s *service) listTool(_ context.Context, _ *mcp.CallToolRequest, in listToolInput) (*mcp.CallToolResult, any, error) {
	if in.Limit < 0 || in.Offset < 0 {
		return nil, nil, fmt.Errorf("limit and offset must not be negative")
	}
	c, err := s.catalog()
	if err != nil {
		return nil, nil, err
	}
	query := strings.ToLower(strings.TrimSpace(in.Query))
	group := normalizeGroup(in.Group)
	uriGroup := strings.HasPrefix(group, "skill://")
	if uriGroup {
		var ok bool
		group, ok = canonical(group)
		if !ok {
			return nil, nil, fmt.Errorf("invalid skill URI prefix")
		}
	}
	type match struct {
		skill *Skill
		rank  int
	}
	var matches []match
	for _, skill := range c.Skills {
		path := skill.src.RelPath
		if uriGroup {
			// A tracked root's published URI includes its skill name.
			path = skill.URI
		}
		if group != "" && !inGroup(path, group) {
			continue
		}
		name, _ := skill.Frontmatter["name"].(string)
		desc, _ := skill.Frontmatter["description"].(string)
		rank := 0
		if query != "" {
			nameLower := strings.ToLower(name)
			switch {
			case nameLower == query:
				rank = 0
			case strings.HasPrefix(nameLower, query):
				rank = 1
			case strings.Contains(nameLower, query):
				rank = 2
			case strings.Contains(strings.ToLower(desc), query):
				rank = 3
			default:
				continue
			}
		}
		// Rank non-underscore groups ahead of third-party _-prefixed collections.
		rank = rank*2 + boolInt(strings.HasPrefix(skill.src.RelPath, "_"))
		matches = append(matches, match{skill: skill, rank: rank})
	}
	slices.SortStableFunc(matches, func(a, b match) int { return a.rank - b.rank })
	total := len(matches)
	if total == 0 {
		return textResult("No skills match (0 total)."), nil, nil
	}
	if in.Offset >= total {
		return textResult(fmt.Sprintf("No skills at offset %d (total %d).", in.Offset, total)), nil, nil
	}
	limit := in.Limit
	if limit == 0 {
		limit = listLimit
	}
	end := in.Offset + min(limit, total-in.Offset)
	var b strings.Builder
	fmt.Fprintf(&b, "Showing %d-%d of %d total skills.\n", in.Offset+1, end, total)
	for _, m := range matches[in.Offset:end] {
		name, _ := m.skill.Frontmatter["name"].(string)
		desc, _ := m.skill.Frontmatter["description"].(string)
		fmt.Fprintf(&b, "- %s: %s\n  %s\n", name, strings.Join(strings.Fields(desc), " "), m.skill.URI)
	}
	if end < total {
		fmt.Fprintf(&b, "\n%d more skills match; pass offset=%d for the next page or raise limit.\n", total-end, end)
	}
	return textResult(b.String()), nil, nil
}

func normalizeGroup(group string) string {
	group = strings.TrimSpace(group)
	if group == "*" || group == "skill://" || group == "skill://*" {
		return ""
	}
	group = strings.TrimSuffix(group, "/*")
	group = strings.TrimSuffix(group, "/")
	return group
}

func inGroup(path, group string) bool {
	return path == group || strings.HasPrefix(path, group+"/")
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func (s *service) readTool(_ context.Context, _ *mcp.CallToolRequest, in readToolInput) (*mcp.CallToolResult, any, error) {
	c, err := s.catalog()
	if err != nil {
		return nil, nil, err
	}
	data, err := c.Read(in.URI)
	if errors.Is(err, errNotFound) {
		return nil, nil, fmt.Errorf("no skill file %s; list_skills gives the skill URIs", in.URI)
	}
	if err != nil {
		return nil, nil, err
	}
	if !utf8.Valid(data) {
		return nil, nil, fmt.Errorf("%s is a binary file", in.URI)
	}
	var b strings.Builder
	b.WriteString(string(data))
	skill, ok := c.Skill(in.URI)
	others := ok && len(skill.Resources) > 1
	if s.edit != nil || others {
		b.WriteString("\n\n---\n")
	}
	if s.edit != nil {
		// The revision is what an edit is checked against.
		fmt.Fprintf(&b, "Revision: %s\n", c.Revision(in.URI))
	}
	if others {
		b.WriteString("Other files in this skill (read them with read_skill):\n")
		for _, f := range skill.Resources {
			if f.URI != skill.URI {
				fmt.Fprintf(&b, "- %s\n", f.URI)
			}
		}
	}
	return textResult(b.String()), nil, nil
}
