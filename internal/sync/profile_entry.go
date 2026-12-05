package sync

import (
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/utils"
)

type EntryClass string

const (
	EntryAbsent       EntryClass = "absent"
	EntryManagedLink  EntryClass = "managed_link"
	EntryCleanCopy    EntryClass = "clean_copy"
	EntryModifiedCopy EntryClass = "modified_copy"
	EntryUnmanaged    EntryClass = "unmanaged"
)

type EntryInput struct {
	Name, Path, SourceRoot string
	Manifest               *Manifest
	Skills                 []DiscoveredSkill
}

type EntryClassification struct {
	Class               EntryClass
	Fingerprint, Reason string
}

type EntryChange struct {
	Target      string     `json:"target"`
	Entry       string     `json:"entry"`
	Step        string     `json:"step"`
	Class       EntryClass `json:"class"`
	Reason      string     `json:"reason"`
	Fingerprint string     `json:"-"`
}
type DiscardEntry struct{ Target, Entry, Fingerprint string }

func CopyOutputFingerprint(dir string) (string, error) {
	return DirChecksumWithIgnore(dir, DefaultFileIgnorePatterns())
}

func discardAllowed(target, name string, entry EntryClassification, discard []DiscardEntry) bool {
	if entry.Class != EntryModifiedCopy || entry.Fingerprint == "" {
		return false
	}
	for _, d := range discard {
		if d.Target == target && d.Entry == name && d.Fingerprint == entry.Fingerprint {
			return true
		}
	}
	return false
}

func ClassifyEntry(in EntryInput) EntryClassification {
	info, err := os.Lstat(in.Path)
	if os.IsNotExist(err) {
		return EntryClassification{Class: EntryAbsent}
	}
	managed := ""
	if in.Manifest != nil {
		managed = in.Manifest.Managed[in.Name]
	}
	if err != nil {
		if managed != "" && managed != manifestSymlink {
			return EntryClassification{Class: EntryModifiedCopy, Reason: err.Error()}
		}
		return EntryClassification{Class: EntryUnmanaged, Reason: err.Error()}
	}
	if utils.IsLinkMode(in.Path, info.Mode()) {
		if managed == manifestSymlink && in.SourceRoot != "" {
			link, linkErr := utils.ResolveLinkTarget(in.Path)
			root, rootErr := filepath.Abs(in.SourceRoot)
			if linkErr == nil && rootErr == nil {
				root = utils.ResolveSymlink(root)
				link = utils.ResolveSymlink(link)
				if utils.PathHasPrefix(link, strings.TrimSuffix(root, string(filepath.Separator))+string(filepath.Separator)) {
					return EntryClassification{Class: EntryManagedLink}
				}
			}
		}
		return EntryClassification{Class: EntryUnmanaged, Reason: "link is not a recorded link into the skills source"}
	}
	if !info.IsDir() || managed == "" || managed == manifestSymlink {
		return EntryClassification{Class: EntryUnmanaged, Reason: "entry is not a recorded copy"}
	}
	sum, _ := CopyOutputFingerprint(in.Path)
	if in.Manifest.Naming[in.Name] == "prefixed" {
		for _, skill := range in.Skills {
			for _, candidate := range targetNameCandidates(skill) {
				if candidate.name != in.Name || candidate.naming != "prefixed" {
					continue
				}
				if matchesPrefixedCopy(skill.SourcePath, in.Path, in.Name) {
					return EntryClassification{Class: EntryCleanCopy, Fingerprint: sum}
				}
			}
		}
	}
	if recorded := in.Manifest.Managed[in.Name]; recorded != "" && recorded == sum {
		return EntryClassification{Class: EntryCleanCopy, Fingerprint: sum}
	}
	return EntryClassification{Class: EntryModifiedCopy, Fingerprint: sum, Reason: "copy was edited or could not be verified"}
}

func matchesPrefixedCopy(source, target, name string) bool {
	tmp, err := os.MkdirTemp("", "skillshare-profile-copy-")
	if err != nil {
		return false
	}
	defer os.RemoveAll(tmp)
	dst := filepath.Join(tmp, "copy")
	if err := copySkillToTarget(source, dst, name, DefaultFileIgnorePatterns()); err != nil {
		return false
	}
	want, err := CopyOutputFingerprint(dst)
	if err != nil {
		return false
	}
	got, err := CopyOutputFingerprint(target)
	return err == nil && got == want
}
