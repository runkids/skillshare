package skillserve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func connect(t *testing.T, src string) *mcp.ClientSession {
	t.Helper()
	return connectWith(t, src, nil)
}

func connectWith(t *testing.T, src string, opts *mcp.ClientOptions) *mcp.ClientSession {
	t.Helper()
	return connectServer(t, src, Options{Version: "test", Warn: io.Discard}, opts)
}

func connectServer(t *testing.T, src string, so Options, opts *mcp.ClientOptions) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	srv, err := NewServer(&Builder{Source: src}, so)
	if err != nil {
		t.Fatal(err)
	}
	ct, st := mcp.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() })
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "v1"}, opts)
	if err := mcp.AddSendingCustomMethod[*directoryParams, *directoryResult](client, "resources/directory/read"); err != nil {
		t.Fatal(err)
	}
	if err := mcp.AddSendingCustomMethod[*listSkillsParams, *listSkillsResult](client, methodList); err != nil {
		t.Fatal(err)
	}
	if err := mcp.AddSendingCustomMethod[*getSkillParams, *getSkillResult](client, methodGet); err != nil {
		t.Fatal(err)
	}
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func listSkills(t *testing.T, cs *mcp.ClientSession, cursor string) *listSkillsResult {
	t.Helper()
	res, err := mcp.CallCustomMethod[*listSkillsParams, *listSkillsResult](context.Background(), cs, methodList, &listSkillsParams{Cursor: cursor})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestServer_DeclaresSkillsExtension(t *testing.T) {
	cs := connect(t, t.TempDir())
	caps := cs.InitializeResult().Capabilities
	if _, ok := caps.Extensions[extensionID]; !ok || caps.Resources == nil {
		t.Errorf("capabilities = %+v, want resources and %s", caps, extensionID)
	}
	ext := caps.Extensions[extensionID]
	data, _ := json.Marshal(ext)
	var capability map[string]any
	if err := json.Unmarshal(data, &capability); err != nil || capability["directoryRead"] != true {
		t.Errorf("directory capability = %s", data)
	}
}

func TestServer_ListPaginatesWholeEntries(t *testing.T) {
	src := t.TempDir()
	for i := range pageSize + 1 {
		name := fmt.Sprintf("s%03d", i)
		writeFile(t, filepath.Join(src, name, "SKILL.md"), skillMD(name))
	}
	cs := connect(t, src)

	first := listSkills(t, cs, "")
	if len(first.Skills) != pageSize || first.NextCursor == "" || first.ResultType != "complete" || first.CacheScope == "" {
		t.Fatalf("first page: %d skills, cursor %q, resultType %q, cacheScope %q", len(first.Skills), first.NextCursor, first.ResultType, first.CacheScope)
	}
	second := listSkills(t, cs, first.NextCursor)
	if len(second.Skills) != 1 || second.NextCursor != "" {
		t.Errorf("second page: %d skills, cursor %q, want the last skill and no cursor", len(second.Skills), second.NextCursor)
	}
}

// The catalog may be rebuilt between pages; a skill added ahead of the cursor
// must not shift the next page onto entries already returned.
func TestServer_ListContinuesAfterTheLastSkillReturned(t *testing.T) {
	src := t.TempDir()
	for i := range pageSize + 1 {
		name := fmt.Sprintf("s%03d", i)
		writeFile(t, filepath.Join(src, name, "SKILL.md"), skillMD(name))
	}
	cs := connect(t, src) // Refresh 0: every call rebuilds

	first := listSkills(t, cs, "")
	writeFile(t, filepath.Join(src, "a000", "SKILL.md"), skillMD("a000"))
	second := listSkills(t, cs, first.NextCursor)
	if len(second.Skills) != 1 || second.Skills[0].URI != "skill://s100/SKILL.md" {
		t.Errorf("second page = %v, want only skill://s100/SKILL.md", second.Skills)
	}
}

func TestServer_GetUnknownSkillIsInvalidParams(t *testing.T) {
	cs := connect(t, t.TempDir())
	_, err := mcp.CallCustomMethod[*getSkillParams, *getSkillResult](context.Background(), cs, methodGet, &getSkillParams{URI: "skill://missing/SKILL.md"})
	var rpcErr *jsonrpc.Error
	if !errors.As(err, &rpcErr) || rpcErr.Code != jsonrpc.CodeInvalidParams {
		t.Errorf("err = %v, want -32602", err)
	}
}

func TestServer_ReadsSkillFileAsMarkdown(t *testing.T) {
	src := t.TempDir()
	writeFile(t, filepath.Join(src, "doc/SKILL.md"), skillMD("doc"))
	cs := connect(t, src)

	res, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: "skill://doc/SKILL.md"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Contents) != 1 || res.Contents[0].Text != skillMD("doc") || res.Contents[0].MIMEType != "text/markdown" {
		t.Errorf("contents = %+v", res.Contents)
	}
}

func TestHTTPHandler_RequiresBearerToken(t *testing.T) {
	srv, err := NewServer(&Builder{Source: t.TempDir()}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	h := HTTPHandler(srv, "s3cret")
	for _, auth := range []string{"", "Bearer wrong"} {
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/", strings.NewReader(`{}`))
		req.Header.Set("Authorization", auth)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("Authorization %q: status %d, want 401", auth, rec.Code)
		}
	}
}

// A web page in the browser must not reach a loopback server that has no token.
func TestHTTPHandler_RejectsCrossOriginBrowserRequests(t *testing.T) {
	srv, err := NewServer(&Builder{Source: t.TempDir()}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8765/", strings.NewReader(`{}`))
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	HTTPHandler(srv, "").ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("cross-origin request: status %d, want 403", rec.Code)
	}
}

func TestServer_SeesNewSkillWithoutRestart(t *testing.T) {
	src := t.TempDir()
	cs := connect(t, src)
	if got := listSkills(t, cs, ""); len(got.Skills) != 0 {
		t.Fatalf("got %d skills, want 0", len(got.Skills))
	}
	writeFile(t, filepath.Join(src, "late/SKILL.md"), skillMD("late"))

	res, err := mcp.CallCustomMethod[*getSkillParams, *getSkillResult](context.Background(), cs, methodGet, &getSkillParams{URI: "skill://late/SKILL.md"})
	if err != nil || res.Skill == nil || res.Skill.Frontmatter["name"] != "late" {
		t.Errorf("get late = %+v, %v", res, err)
	}
}

func callTool(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res.Content[0].(*mcp.TextContent).Text, res.IsError
}

func TestServer_ToolsListAndReadSkillsForClientsWithoutTheExtension(t *testing.T) {
	src := t.TempDir()
	writeFile(t, filepath.Join(src, "pdf", "SKILL.md"), skillMD("pdf"))
	writeFile(t, filepath.Join(src, "pdf", "references", "guide.md"), "# Guide\n")
	writeFile(t, filepath.Join(src, "review", "SKILL.md"), skillMD("review"))
	cs := connect(t, src)

	tools, err := cs.ListTools(context.Background(), nil)
	if err != nil || len(tools.Tools) != 2 {
		t.Fatalf("tools/list = %v, %v; want list_skills and read_skill", tools, err)
	}
	for _, tool := range tools.Tools {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s annotations = %+v, want readOnlyHint so clients do not ask to approve a read", tool.Name, tool.Annotations)
		}
	}
	list, _ := callTool(t, cs, "list_skills", map[string]any{"query": "PDF"})
	if !strings.Contains(list, "skill://pdf/SKILL.md") || strings.Contains(list, "review") {
		t.Errorf("list_skills query=PDF:\n%s", list)
	}
	body, _ := callTool(t, cs, "read_skill", map[string]any{"uri": "skill://pdf/SKILL.md"})
	if !strings.Contains(body, "# pdf") || !strings.Contains(body, "skill://pdf/references/guide.md") {
		t.Errorf("read_skill SKILL.md should return the body and list the other files:\n%s", body)
	}
	if msg, isErr := callTool(t, cs, "read_skill", map[string]any{"uri": "skill://pdf/../review/SKILL.md"}); !isErr {
		t.Errorf("read_skill outside the skill = %q, want a tool error", msg)
	}
}

func TestServer_HidesToolsFromClientsWithTheExtension(t *testing.T) {
	caps := &mcp.ClientCapabilities{}
	caps.AddExtension(extensionID, map[string]any{})
	cs := connectWith(t, t.TempDir(), &mcp.ClientOptions{Capabilities: caps})
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Tools) != 0 {
		t.Errorf("tools = %d, want none: the client loads skills natively", len(res.Tools))
	}
}

func TestServer_ListSkillsGroupFilterAndPagination(t *testing.T) {
	src := t.TempDir()
	for _, path := range []string{
		"vstack/write-like-me",
		"vstack/other",
		"_hookdeck/skill",
		"solo",
	} {
		name := filepath.Base(path)
		writeFile(t, filepath.Join(src, path, "SKILL.md"), skillMD(name))
	}
	cs := connect(t, src)

	for _, group := range []string{"vstack", "skill://vstack/*"} {
		list, _ := callTool(t, cs, "list_skills", map[string]any{"group": group})
		if !strings.Contains(list, "skill://vstack/write-like-me/SKILL.md") ||
			!strings.Contains(list, "skill://vstack/other/SKILL.md") ||
			strings.Contains(list, "skill://_hookdeck/") || strings.Contains(list, "skill://solo/") {
			t.Errorf("list_skills group=%q:\n%s", group, list)
		}
		if !strings.Contains(list, "of 2 total skills") {
			t.Errorf("list_skills group=%q missing total count:\n%s", group, list)
		}
	}

	first, _ := callTool(t, cs, "list_skills", map[string]any{"limit": 2})
	if !strings.Contains(first, "Showing 1-2 of 4 total skills") ||
		!strings.Contains(first, "skill://solo/SKILL.md") || !strings.Contains(first, "skill://vstack/other/SKILL.md") ||
		strings.Contains(first, "skill://vstack/write-like-me/SKILL.md") {
		t.Errorf("first page:\n%s", first)
	}
	second, _ := callTool(t, cs, "list_skills", map[string]any{"limit": 2, "offset": 2})
	if !strings.Contains(second, "Showing 3-4 of 4 total skills") ||
		!strings.Contains(second, "skill://vstack/write-like-me/SKILL.md") ||
		strings.Contains(second, "skill://solo/SKILL.md") || strings.Contains(second, "more skills match") {
		t.Errorf("second page:\n%s", second)
	}
}

func TestServer_ListSkillsRanksUserSkillsAndExactNames(t *testing.T) {
	src := t.TempDir()
	writeFile(t, filepath.Join(src, "_dzhng/tool/SKILL.md"), skillMD("tool"))
	writeFile(t, filepath.Join(src, "_hookdeck/helper/SKILL.md"), skillMD("helper"))
	writeFile(t, filepath.Join(src, "vstack/write-like-me/SKILL.md"), skillMD("write-like-me"))
	writeFile(t, filepath.Join(src, "local/SKILL.md"), skillMD("local"))
	cs := connect(t, src)

	list, _ := callTool(t, cs, "list_skills", map[string]any{})
	userIdx := strings.Index(list, "skill://vstack/write-like-me/SKILL.md")
	localIdx := strings.Index(list, "skill://local/SKILL.md")
	thirdIdx := strings.Index(list, "skill://_dzhng/tool/SKILL.md")
	if userIdx < 0 || localIdx < 0 || thirdIdx < 0 || userIdx > thirdIdx || localIdx > thirdIdx {
		t.Errorf("non-underscore skills should precede third-party groups:\n%s", list)
	}

	src2 := t.TempDir()
	desc := func(name, description string) string {
		return "---\nname: " + name + "\ndescription: " + description + "\n---\n# " + name + "\n"
	}
	writeFile(t, filepath.Join(src2, "adesc/SKILL.md"), desc("adesc", "Use when target appears in the description"))
	writeFile(t, filepath.Join(src2, "target-extra/SKILL.md"), desc("target-extra", "Unrelated"))
	writeFile(t, filepath.Join(src2, "target/SKILL.md"), desc("target", "Unrelated"))
	cs2 := connect(t, src2)

	hits, _ := callTool(t, cs2, "list_skills", map[string]any{"query": "target"})
	exactIdx := strings.Index(hits, "skill://target/SKILL.md")
	prefixIdx := strings.Index(hits, "skill://target-extra/SKILL.md")
	descIdx := strings.Index(hits, "skill://adesc/SKILL.md")
	if exactIdx < 0 || prefixIdx < 0 || descIdx < 0 || exactIdx > prefixIdx || prefixIdx > descIdx {
		t.Errorf("query should rank exact name, then prefix, then description:\n%s", hits)
	}
}

func TestServer_ListSkillsPublishedGroupURI(t *testing.T) {
	src := t.TempDir()
	writeFile(t, filepath.Join(src, "_repo/.git/HEAD"), "ref: refs/heads/main\n")
	writeFile(t, filepath.Join(src, "_repo/SKILL.md"), skillMD("pr"))
	writeFile(t, filepath.Join(src, "_repo/project/SKILL.md"), skillMD("project"))
	writeFile(t, filepath.Join(src, "Team A/test/SKILL.md"), skillMD("test"))
	cs := connect(t, src)
	for group, want := range map[string]string{
		"skill://_repo/pr/*": "skill://_repo/pr/SKILL.md",
		"skill://Team%20A/":  "skill://Team%20A/test/SKILL.md",
		"Team A":             "skill://Team%20A/test/SKILL.md",
	} {
		got, failed := callTool(t, cs, "list_skills", map[string]any{"group": group})
		if failed || !strings.Contains(got, want) || !strings.Contains(got, "of 1 total") {
			t.Errorf("group %q: %s", group, got)
		}
	}
	if got, failed := callTool(t, cs, "list_skills", map[string]any{"group": "skill://bad%zz/*"}); !failed {
		t.Errorf("invalid URI prefix returned %s", got)
	}
}

func TestListSkillsPageBounds(t *testing.T) {
	src := t.TempDir()
	for _, name := range []string{"one", "two"} {
		writeFile(t, filepath.Join(src, name, "SKILL.md"), skillMD(name))
	}
	s := &service{b: &Builder{Source: src}}
	for _, in := range []listToolInput{{Limit: -1}, {Offset: -1}} {
		if _, _, err := s.listTool(context.Background(), nil, in); err == nil {
			t.Errorf("accepted negative pagination: %+v", in)
		}
	}
	for in, want := range map[listToolInput]string{
		{Offset: 2}:                     "No skills at offset 2 (total 2)",
		{Offset: 1, Limit: math.MaxInt}: "Showing 2-2 of 2 total skills",
	} {
		res, _, err := s.listTool(context.Background(), nil, in)
		if err != nil {
			t.Fatal(err)
		}
		if got := res.Content[0].(*mcp.TextContent).Text; !strings.Contains(got, want) {
			t.Errorf("%+v: %s", in, got)
		}
	}
}
