#!/usr/bin/env python3
"""List open pull requests on runkids/skillshare with the facts a contribution
check needs: size, the issues each one links, and whether a linked issue has the
`approved` label (CONTRIBUTING.md, "Larger Features and Design Changes").
Read-only: it posts nothing.

  python3 scripts/github/approved_label.py            # every open PR
  python3 scripts/github/approved_label.py 1273 '#1292' # these PRs (numbers or URLs)
  python3 scripts/github/approved_label.py --json     # machine-readable

It does not decide whether a PR is a small or a larger change: the
skillshare-contribution-check skill judges that from the diff. It calls the
GitHub API through `gh`, so it uses the account `gh` is logged in as.
"""

import json
import re
import subprocess
import sys

REPO = "runkids/skillshare"
LABEL = "approved"
MAINTAINERS = {"OWNER", "MEMBER", "COLLABORATOR"}


def skip_reason(pr, files):
    """Why the pull request needs no contribution check, or None."""
    if pr["author_association"] in MAINTAINERS:
        return "maintainer"
    if pr["user"]["type"] == "Bot":
        return "bot"
    if files and all(f.startswith("proposals/") for f in files):
        return "proposal"
    return None


def linked_issues(body, repo):
    """Issue numbers the description links with a keyword, in order, once each.

    A bare #N does not count: descriptions also cite issues they do not
    implement ("#934, referenced below; not closed by this pull request").
    Code and HTML comments, such as the PR template's hints, are ignored.
    """
    body = re.sub(r"```.*?(?:```|$)|`[^`\n]*`|<!--.*?(?:-->|$)", " ", body or "", flags=re.DOTALL)
    url = r"https?://(?:www\.)?github\.com/" + re.escape(repo) + r"/issues/\d+\b"
    one = r"(?:\[#\d+\]\(" + url + r"\)|(?:" + re.escape(repo) + r")?#\d+\b|" + url + r")"
    keyword = r"\b(?:close[sd]?|fix(?:e[sd])?|resolve[sd]?|part\s+of|implements?|refs?|references|addresses)\b"
    linked = re.compile(keyword + r"[\s:*_(]*(?:issue\s+)?" + one + r"(?:\s*(?:,|and)\s*" + one + r")*", re.IGNORECASE)
    negated = re.compile(r"(?:\bnot|\bnever|\bcannot|n't)[ \t]+(?:\w+[ \t]+)?$", re.IGNORECASE)
    numbers = []
    for m in linked.finditer(body):
        if negated.search(body[max(0, m.start() - 30):m.start()]):
            continue
        for ref in re.finditer(r"#(\d+)\b|/issues/(\d+)\b", m.group(0)):
            n = int(ref.group(1) or ref.group(2))
            if n not in numbers:
                numbers.append(n)
    return numbers


def first_approved(numbers, lookup):
    """The first number that lookup reports as an issue with the label, or None."""
    for n in numbers:
        issue = lookup(n)
        if issue and "pull_request" not in issue and LABEL in [l["name"] for l in issue.get("labels", [])]:
            return n
    return None


def pr_numbers(args):
    """Pull request numbers from arguments such as 1292, #1292 or a PR URL."""
    numbers = []
    for a in args:
        m = re.fullmatch(r"#?(\d+)", a) or re.fullmatch(r"https?://(?:www\.)?github\.com/" + re.escape(REPO) + r"/pull/(\d+)\S*", a)
        if not m:
            sys.exit(f"not a pull request number or URL in {REPO}: {a}")
        numbers.append(int(m.group(1)))
    return numbers


def gh_api(path, paginate=False):
    """GET path through gh; None for a missing (404) or deleted (410) resource."""
    cmd = ["gh", "api", "--paginate", "--slurp", path] if paginate else ["gh", "api", path]
    out = subprocess.run(cmd, capture_output=True, text=True)
    if out.returncode != 0:
        if re.search(r"HTTP 404|HTTP 410", out.stderr):
            return None
        sys.exit(f"gh api {path}: {out.stderr.strip()}")
    data = json.loads(out.stdout)
    return [item for page in data for item in page] if paginate else data


def check(pr, lookup):
    row = {
        "number": pr["number"],
        "title": pr["title"],
        "author": pr["user"]["login"],
        "draft": pr["draft"],
        "updated": pr["updated_at"],
        "files": None,
        "lines": None,
        "linked": linked_issues(pr["body"], REPO),
        "approved_issue": None,
    }
    skip = skip_reason(pr, [])
    if not skip:
        changed = gh_api(f"repos/{REPO}/pulls/{pr['number']}/files?per_page=100", paginate=True) or []
        row["files"] = len(changed)
        row["lines"] = sum(f["additions"] + f["deletions"] for f in changed)
        skip = skip_reason(pr, [f["filename"] for f in changed])
    if not skip:
        row["approved_issue"] = first_approved(row["linked"], lookup)
    row["verdict"] = f"skip ({skip})" if skip else ("approved" if row["approved_issue"] else "unapproved")
    return row


def main(argv):
    as_json = "--json" in argv
    numbers = pr_numbers([a for a in argv if a != "--json"])
    if numbers:
        prs = []
        for n in numbers:
            pr = gh_api(f"repos/{REPO}/pulls/{n}")
            if not pr:
                sys.exit(f"#{n} is not a pull request in {REPO}")
            prs.append(pr)
    else:
        prs = gh_api(f"repos/{REPO}/pulls?state=open&per_page=100", paginate=True)
    issues = {}

    def lookup(n):
        if n not in issues:
            issues[n] = gh_api(f"repos/{REPO}/issues/{n}")
        return issues[n]

    rows = [check(pr, lookup) for pr in prs]
    if as_json:
        print(json.dumps(rows, indent=2))
        return 0
    for r in rows:
        linked = ", ".join(f"#{n}" for n in r["linked"]) or "-"
        size = "-" if r["files"] is None else f"{r['files']} files, {r['lines']} lines"
        print(f"#{r['number']}\t{r['verdict']}\t{r['author']}\t{size}\tlinked {linked}\t{r['title'][:70]}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
