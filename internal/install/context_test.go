package install

import "testing"

func TestTrackedInstallCommand_QuotesRecordedValues(t *testing.T) {
	for _, tc := range []struct {
		entry SkillEntryDTO
		want  string
	}{
		{SkillEntryDTO{Name: "_team", Source: "github.com/acme/team", Branch: "main"}, "skillshare install github.com/acme/team --track --kind skill --name _team --branch main --force -g"},
		{SkillEntryDTO{Name: "_team", Group: "my team", Source: "/srv/it's here/team.git"}, `skillshare install '/srv/it'\''s here/team.git' --track --kind skill --name _team --into 'my team' --force -g`},
	} {
		if got := tc.entry.TrackedInstallCommand(); got != tc.want {
			t.Errorf("got  %s\nwant %s", got, tc.want)
		}
	}
}
