package config

import "testing"

func TestValidateExtraRemote(t *testing.T) {
	for _, e := range []ExtraConfig{
		{Name: "rules", Remote: "owner/repo", Source: "rules"},
		{Name: "rules", Branch: "main"},
		{Name: "rules", Remote: "/tmp/rules"},
	} {
		if err := ValidateExtraConfig(e); err == nil {
			t.Errorf("accepted %+v", e)
		}
	}
	if err := ValidateExtraConfig(ExtraConfig{Name: "rules", Remote: "owner/repo", Branch: "main"}); err != nil {
		t.Fatal(err)
	}
}

func TestProjectExtraRejectsRemote(t *testing.T) {
	c := &Config{}
	_, err := c.resolveProjectExtras("/tmp/project", "/tmp/project", "project", []ExtraConfig{{Name: "rules", Remote: "owner/repo"}})
	if err == nil {
		t.Fatal("project extra accepted remote")
	}
}

func TestExtraRemoteRejectsCredentials(t *testing.T) {
	for _, remote := range []string{"https://" + "user:password@" + "github.com/owner/repo", "https://" + "token@" + "github.com/owner/repo"} {
		if err := ValidateExtraRemote(ExtraConfig{Name: "rules", Remote: remote}); err == nil {
			t.Errorf("accepted credentials in %q", remote)
		}
	}
	if err := ValidateExtraRemote(ExtraConfig{Name: "rules", Remote: "git@github.com:owner/repo.git"}); err != nil {
		t.Fatal(err)
	}
}
