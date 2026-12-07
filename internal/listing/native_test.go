package listing

import (
	"strings"
	"testing"
)

func TestSetJSONKeepsOtherMembersAndComments(t *testing.T) {
	in := "{\n  // user comment\n  \"model\": \"opus\",\n  \"hooks\": {}\n}\n"
	out, err := setJSON([]byte(in), "skillListingBudgetFraction", 0.02)
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, want := range []string{"// user comment", "\"model\": \"opus\"", "\"hooks\": {}", "\"skillListingBudgetFraction\": 0.02"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
	value, present, err := currentValue("settings.json", out, "skillListingBudgetFraction")
	if err != nil || !present || value != "0.02" {
		t.Fatalf("currentValue = %q, %v, %v", value, present, err)
	}

	out, err = setJSON(out, "skillListingBudgetFraction", 0.05)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(out), "skillListingBudgetFraction") != 1 || !strings.Contains(string(out), ": 0.05") {
		t.Fatalf("update did not replace the value in place:\n%s", out)
	}

	out, err = removeJSON(out, "skillListingBudgetFraction")
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != in {
		t.Fatalf("remove must restore the file:\n%q\nwant\n%q", out, in)
	}
}

func TestSetJSONCreatesFile(t *testing.T) {
	out, err := setJSON(nil, "skillListingBudgetFraction", 0.02)
	if err != nil {
		t.Fatal(err)
	}
	if value, present, _ := currentValue("settings.json", out, "skillListingBudgetFraction"); !present || value != "0.02" {
		t.Fatalf("new file = %s", out)
	}
}

func TestSetJSONKeepsCommentsOfAnEmptyObject(t *testing.T) {
	out, err := setJSON([]byte("{\n  // TODO\n}\n"), "skillListingBudgetFraction", 0.02)
	if err != nil {
		t.Fatal(err)
	}
	if want := "{\n  // TODO\n  \"skillListingBudgetFraction\": 0.02\n}\n"; string(out) != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestRemoveJSONKeepsCommentsAroundTheKey(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{
			"trailing comment of the line before, key last",
			"{\n  \"theme\": \"dark\", // keep dark\n  \"skillListingBudgetFraction\": 0.02\n}\n",
			"{\n  \"theme\": \"dark\" // keep dark\n}\n",
		},
		{
			"section comment, key in the middle",
			"{\n  \"a\": 1,\n  // limits\n  \"skillListingBudgetFraction\": 0.02,\n  \"b\": 2\n}\n",
			"{\n  \"a\": 1,\n  // limits\n  \"b\": 2\n}\n",
		},
		{
			"block comment after the previous value leaves no trailing comma",
			"{\n  \"a\": 1 /* x */,\n  \"skillListingBudgetFraction\": 0.02\n}\n",
			"{\n  \"a\": 1 /* x */\n}\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, err := removeJSON([]byte(c.in), "skillListingBudgetFraction")
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != c.want {
				t.Fatalf("got %q, want %q", out, c.want)
			}
		})
	}
}

func TestCurrentValueTellsAStringFromANumber(t *testing.T) {
	value, present, err := currentValue("settings.json", []byte(`{"skillListingBudgetFraction": "0.02"}`), "skillListingBudgetFraction")
	if err != nil || !present || value == "0.02" {
		t.Fatalf("a string must not equal the number: %q, %v, %v", value, present, err)
	}
}

func TestSetTOML(t *testing.T) {
	cases := []struct {
		name, in, want string
		created        bool
	}{
		{"new table at the end", "model = \"o3\"\n", "model = \"o3\"\n\n[skills]\nmax_context_tokens = 8000\n", true},
		{"existing table", "[skills]\nenabled = true\n\n[mcp_servers.x]\ncommand = \"x\"\n", "[skills]\nmax_context_tokens = 8000\nenabled = true\n\n[mcp_servers.x]\ncommand = \"x\"\n", false},
		{"existing key keeps indent and comment", "[skills]\n  max_context_tokens = 4000 # mine\n", "[skills]\n  max_context_tokens = 8000 # mine\n", false},
		{"dotted root key", "skills.max_context_tokens = 4000\n[other]\na = 1\n", "skills.max_context_tokens = 8000\n[other]\na = 1\n", false},
		{"other dotted root key", "skills.enabled = true\n\n[other]\na = 1\n", "skills.enabled = true\nskills.max_context_tokens = 8000\n\n[other]\na = 1\n", false},
		{"empty file", "", "[skills]\nmax_context_tokens = 8000\n", true},
		{"crlf", "a = 1\r\n", "a = 1\r\n\r\n[skills]\r\nmax_context_tokens = 8000\r\n", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, created, err := setTOML([]byte(c.in), "skills.max_context_tokens", 8000, "tokens")
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != c.want || created != c.created {
				t.Fatalf("got (created %v):\n%q\nwant:\n%q", created, out, c.want)
			}
		})
	}
}

func TestSetTOMLRefusesInlineTable(t *testing.T) {
	if _, _, err := setTOML([]byte("skills = { enabled = true }\n"), "skills.max_context_tokens", 8000, "tokens"); err == nil {
		t.Fatal("expected an error for an inline table")
	}
}

func TestRemoveTOMLDropsOnlyCreatedEmptyTable(t *testing.T) {
	created := "model = \"o3\"\n\n[skills]\nmax_context_tokens = 8000\n"
	out, err := removeTOML([]byte(created), "skills.max_context_tokens", true)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != "model = \"o3\"\n" {
		t.Fatalf("got %q", out)
	}

	shared := "[skills]\nmax_context_tokens = 8000\nenabled = true\n"
	out, err = removeTOML([]byte(shared), "skills.max_context_tokens", true)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != "[skills]\nenabled = true\n" {
		t.Fatalf("got %q", out)
	}

	kept := "[skills]\nmax_context_tokens = 8000\n"
	out, err = removeTOML([]byte(kept), "skills.max_context_tokens", false)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != "[skills]\n" {
		t.Fatalf("a table skillshare did not create must stay, got %q", out)
	}
}
