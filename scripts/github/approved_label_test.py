import unittest

from approved_label import first_approved, linked_issues, pr_numbers, skip_reason

REPO = "runkids/skillshare"


def pr(association="CONTRIBUTOR", user_type="User"):
    return {"author_association": association, "user": {"type": user_type}}


CODE = ["internal/sync/sync.go"]


class SkipReasonTest(unittest.TestCase):
    def test_contributor_code_is_checked(self):
        self.assertIsNone(skip_reason(pr(), CODE))

    def test_maintainers_and_bots_are_skipped(self):
        self.assertEqual(skip_reason(pr(association="OWNER"), CODE), "maintainer")
        self.assertEqual(skip_reason(pr(association="NONE", user_type="Bot"), CODE), "bot")

    def test_only_proposal_files_are_skipped(self):
        self.assertEqual(skip_reason(pr(), ["proposals/934-fleet.md"]), "proposal")
        self.assertIsNone(skip_reason(pr(), ["proposals/934-fleet.md"] + CODE))


class LinkedIssuesTest(unittest.TestCase):
    def test_keywords_link_issues_once_each(self):
        body = "Closes #12\nPart of #1249 (the plugin part)\nfixes #12 and resolves #7\nRefs #823 (slice 3)"
        self.assertEqual(linked_issues(body, REPO), [12, 1249, 7, 823])

    def test_markdown_forms_link(self):
        self.assertEqual(linked_issues("**Closes:** #823", REPO), [823])
        self.assertEqual(linked_issues("Closes [#823](https://github.com/runkids/skillshare/issues/823)", REPO), [823])
        self.assertEqual(linked_issues("Fixes:#5", REPO), [5])

    def test_lists_link_every_issue(self):
        self.assertEqual(linked_issues("Closes #12, #823 and #9", REPO), [12, 823, 9])

    def test_issue_references_in_this_repo_link(self):
        body = "Closes https://github.com/runkids/skillshare/issues/823\nRefs https://www.github.com/runkids/skillshare/issues/239\nFixes runkids/skillshare#7"
        self.assertEqual(linked_issues(body, REPO), [823, 239, 7])

    def test_other_repos_do_not_link(self):
        body = "Closes https://github.com/other/skillshare/issues/823\nFixes someorg/tool#1212"
        self.assertEqual(linked_issues(body, REPO), [])

    def test_bare_or_negated_mentions_do_not_link(self):
        body = ("#934, referenced below; not closed by this pull request.\nRelated to #202\n"
                "This does not close #77\nI cannot fix #5 alone\nDoesn't fully fix #6")
        self.assertEqual(linked_issues(body, REPO), [])

    def test_negation_in_an_earlier_sentence_keeps_it(self):
        self.assertEqual(linked_issues("No change to defaults, not breaking.\n\nCloses #12", REPO), [12])

    def test_parenthesised_reference_links(self):
        self.assertEqual(linked_issues("Closes (#5)", REPO), [5])

    def test_negation_after_the_link_keeps_it(self):
        self.assertEqual(linked_issues("Refs #823 (later slices finish it, so this does not close it)", REPO), [823])

    def test_code_and_comments_do_not_link(self):
        body = "<!-- e.g. Closes #123 -->\n```\nfixes #1\n```\nRun `fixes #2` here\nCloses #9"
        self.assertEqual(linked_issues(body, REPO), [9])

    def test_empty_template_line_does_not_link(self):
        self.assertEqual(linked_issues("## Linked Issue\n\nCloses #\n", REPO), [])
        self.assertEqual(linked_issues(None, REPO), [])


class FirstApprovedTest(unittest.TestCase):
    def lookup(self, n):
        return {
            1: {"labels": [{"name": "feature"}]},
            2: {"labels": [{"name": "approved"}], "pull_request": {}},
            3: {"labels": [{"name": "feature"}, {"name": "approved"}]},
        }.get(n)

    def test_returns_first_issue_with_the_label(self):
        self.assertEqual(first_approved([1, 2, 3], self.lookup), 3)

    def test_pull_request_or_missing_issue_does_not_count(self):
        self.assertIsNone(first_approved([2, 99], self.lookup))


class PrNumbersTest(unittest.TestCase):
    def test_numbers_and_urls(self):
        args = ["1292", "#1273", "https://github.com/runkids/skillshare/pull/1214/files"]
        self.assertEqual(pr_numbers(args), [1292, 1273, 1214])

    def test_anything_else_stops(self):
        for arg in ["abc", "https://github.com/other/skillshare/pull/1"]:
            with self.assertRaises(SystemExit, msg=arg):
                pr_numbers([arg])


if __name__ == "__main__":
    unittest.main()
