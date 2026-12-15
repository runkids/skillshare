package config

import (
	"strings"
	"testing"
)

func TestValidateExtraName(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
	}{
		// valid names
		{name: "rules", wantErr: false},
		{name: "my-commands", wantErr: false},
		{name: "team_prompts", wantErr: false},
		{name: "a1", wantErr: false},
		// reserved names
		{name: "skills", wantErr: true},
		{name: "extras", wantErr: true},
		// empty
		{name: "", wantErr: true},
		// path traversal / invalid characters
		{name: "../escape", wantErr: true},
		{name: "has space", wantErr: true},
		{name: "has/slash", wantErr: true},
		{name: "-starts-dash", wantErr: true},
		{name: "_starts-under", wantErr: true},
		{name: ".hidden", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateExtraName(tc.name)
			if tc.wantErr && err == nil {
				t.Errorf("ValidateExtraName(%q) = nil, want error", tc.name)
			}
			if !tc.wantErr && err != nil {
				t.Errorf("ValidateExtraName(%q) = %v, want nil", tc.name, err)
			}
		})
	}
}

func TestValidateExtraRemoteQueryAndFragment(t *testing.T) {
	for _, suffix := range []string{"?token=x", "#fragment"} {
		err := ValidateExtraRemote(ExtraConfig{Name: "rules", Remote: "https://github.com/owner/repo" + suffix})
		if err == nil || !strings.Contains(err.Error(), "query or fragment") {
			t.Fatalf("%s: %v", suffix, err)
		}
	}
}

func TestValidateExtraName_NoDuplicate(t *testing.T) {
	existing := []ExtraConfig{{Name: "rules"}}

	if err := ValidateExtraNameUnique("rules", existing); err == nil {
		t.Error("ValidateExtraNameUnique(\"rules\", existing) = nil, want error for duplicate")
	}

	if err := ValidateExtraNameUnique("commands", existing); err != nil {
		t.Errorf("ValidateExtraNameUnique(\"commands\", existing) = %v, want nil", err)
	}
}

func TestValidateExtraName_CaseOnlyDifferenceIsDuplicate(t *testing.T) {
	if err := ValidateExtraNameUnique("Rules", []ExtraConfig{{Name: "rules"}}); err == nil {
		t.Error("ValidateExtraNameUnique(\"Rules\", [rules]) = nil, want error")
	}
}

func TestExtraTargetNormalize_ExtensionForcesCopy(t *testing.T) {
	target := ExtraTargetConfig{Mode: "symlink", Extension: "x", Include: []string{"*.md"}}
	target.Normalize()
	if target.Mode != "copy" || len(target.Include) != 1 {
		t.Errorf("got mode %q include %v, want copy with include kept", target.Mode, target.Include)
	}
}

func TestExtraTargetNormalize_SymlinkDropsFilters(t *testing.T) {
	target := ExtraTargetConfig{Mode: "symlink", Include: []string{"*.md"}, Exclude: []string{"a"}}
	target.Normalize()
	if target.Include != nil || target.Exclude != nil {
		t.Errorf("got include %v exclude %v, want both dropped", target.Include, target.Exclude)
	}
}

func TestValidateExtraRemote(t *testing.T) {
	for _, tc := range []struct {
		name            string
		extra           ExtraConfig
		config, wantErr bool
	}{
		{"source", ExtraConfig{Name: "rules", Remote: "owner/repo", Source: "rules"}, true, true},
		{"branch without remote", ExtraConfig{Name: "rules", Branch: "main"}, true, true},
		{"local remote", ExtraConfig{Name: "rules", Remote: "/tmp/rules"}, true, true},
		{"valid config", ExtraConfig{Name: "rules", Remote: "owner/repo", Branch: "main"}, true, false},
		{"password", ExtraConfig{Name: "rules", Remote: "https://" + "user:password@" + "github.com/owner/repo"}, false, true},
		{"token", ExtraConfig{Name: "rules", Remote: "https://" + "token@" + "github.com/owner/repo"}, false, true},
		{"ssh", ExtraConfig{Name: "rules", Remote: "git@github.com:owner/repo.git"}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var err error
			if tc.config {
				err = ValidateExtraConfig(tc.extra)
			} else {
				err = ValidateExtraRemote(tc.extra)
			}
			if (err != nil) != tc.wantErr {
				t.Errorf("error = %v, want error %v", err, tc.wantErr)
			}
		})
	}
}

func TestProjectExtraRejectsRemote(t *testing.T) {
	c := &Config{}
	_, err := c.resolveProjectExtras("/tmp/project", "/tmp/project", "project", []ExtraConfig{{Name: "rules", Remote: "owner/repo"}})
	if err == nil {
		t.Fatal("project extra accepted remote")
	}
}
