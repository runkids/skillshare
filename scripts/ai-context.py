#!/usr/bin/env python3
"""Print the project documentation a task needs. Python 3.8+, standard library only."""
from collections import Counter
import difflib
import fnmatch
import functools
import io
import json
import math
import os
from pathlib import Path
import posixpath
import re
import stat
import subprocess
import sys
import unicodedata
from urllib.parse import unquote

VERSION = '1.1.0'  # x-release-please-version
RESERVED = ('check', 'list', '--version')


def script_root():
    """The script's parent's parent, or its symlink target's when that is the only way to a config."""
    path = os.path.abspath(__file__)
    root = os.path.dirname(os.path.dirname(path))
    if (os.path.islink(path) and not os.environ.get('AI_CONTEXT_CONFIG')
            and os.path.basename(os.path.dirname(path)).lower() != 'scripts'
            and not os.path.exists(os.path.join(root, 'wiki', 'ai-context.json'))):
        root = os.path.dirname(os.path.dirname(os.path.realpath(path)))
    return root


ROOT = os.path.realpath(os.environ.get('AI_CONTEXT_ROOT') or script_root())
CFG_PATH = os.path.realpath(os.environ.get('AI_CONTEXT_CONFIG') or os.path.join(ROOT, 'wiki', 'ai-context.json'))

USAGE = """usage: ai-context.py list | --find <text> | <topic> [<topic>...] | check
  list          show topics and descriptions (default)
  --find        locate literal text in routed sections
  <topic>       print the selected files or sections
  check         validate paths, headings, required text, byte limits and coverage
  --suggest <query>  rank up to three topics without printing their content
  --pack --suggest <query> [--budget N]  pack local recommendations directly
  --pack <topic>... [--budget N]  reuse overlapping sections within N UTF-8 bytes
  --diff <ref>  compare routed topics with a local Git revision
  --version     identify this copy
  -h, --help    print this help"""

# Old templates included empty options even on projects that never used them.
LEGACY = {'mounts': {}, 'indexed': [], 'warnings': {}, 'compactPathLinks': False,
          'okfReservedPages': False}
OLD_FLAGS = {'--json', '--preview', '--dedupe', '--strict'}


def migration(fields):
    raise ValueError('Legacy option(s): ' + ', '.join(fields) +
                     '. Keep the 0.x router or see https://github.com/runkids/agents-context-router/blob/main/skills/agents-context-router/references/migration.md')


def unique_keys(pairs):
    """Refuse a repeated key: json would keep its last value and silently drop the others."""
    seen = set()
    for key, _ in pairs:
        if key in seen:
            raise KeyError(key)
        seen.add(key)
    return dict(pairs)


def load_cfg(text=None):
    if text is None and not os.path.exists(CFG_PATH):
        raise ValueError(f'missing {CFG_PATH}. Check AI_CONTEXT_ROOT and AI_CONTEXT_CONFIG.')
    try:
        if text is None:
            text = Path(CFG_PATH).read_text(encoding='utf-8')
        cfg = json.loads(text, object_pairs_hook=unique_keys)
    except OSError as error:
        raise ValueError(f'config {CFG_PATH}: {error.strerror}') from error
    except UnicodeError as error:
        raise ValueError(f'config {CFG_PATH}: invalid UTF-8: {error}') from error
    except json.JSONDecodeError as error:
        raise ValueError(f'config {CFG_PATH}: invalid JSON: {error}') from error
    except KeyError as error:
        raise ValueError(f'config {CFG_PATH}: duplicate key {error}') from error
    if not isinstance(cfg, dict):
        raise ValueError(f'config {CFG_PATH}: expected an object')
    removed = [key for key, default in LEGACY.items()
               if key in cfg and (type(cfg[key]) is not type(default) or cfg[key] != default)]
    if os.environ.get('AI_CONTEXT_LOG'):
        removed.append('AI_CONTEXT_LOG')
    if removed:
        migration(removed)
    if not isinstance(cfg.get('topics'), dict):
        raise ValueError(f'config {CFG_PATH}: topics: expected an object')
    if not isinstance(cfg.get('stripFrontmatter', False), bool):
        raise ValueError('stripFrontmatter: expected a boolean')
    return cfg


def validate_topic_shape(cfg, name):
    """Reject only topic shapes that cannot render."""
    topic, field = cfg['topics'][name], f'config {CFG_PATH}: topics.{name}'
    if not isinstance(topic, dict):
        raise ValueError(f'{field}: expected an object')
    if not isinstance(topic.get('sources'), list) or not topic['sources']:
        raise ValueError(f'{field}.sources: expected a list with at least one source')
    for source in topic['sources']:
        if not isinstance(source, dict):
            raise ValueError(f'{field}.sources: expected source objects')
        if not isinstance(source.get('path'), str) or not source['path']:
            raise ValueError(f'{field}.sources.path: expected a string with a file path')


def topic_aliases(topic, name):
    aliases = topic.get('aliases', [])
    if not isinstance(aliases, list) or any(not isinstance(a, str) or not a.strip() for a in aliases):
        raise ValueError(f'topics.{name}.aliases: expected a list of nonempty strings')
    return aliases


def validate_check(cfg):
    where = f'config {CFG_PATH}: '
    for field in ('budgets', 'unrouted'):
        if not isinstance(cfg.get(field, {}), dict):
            raise ValueError(f'{where}{field}: expected an object')
    for field in ('rootInstructions', 'wikiDir', 'historyDir', 'routerFile'):
        if not isinstance(cfg.get(field, ''), str):
            raise ValueError(f'{where}{field}: expected a string')
    budgets = cfg.get('budgets', {})
    caps = [('budgets.' + field, budgets.get(field, 0))
            for field in ('rootInstructionsMaxBytes', 'defaultTopicMaxBytes')]
    for name, topic in cfg['topics'].items():
        if name in RESERVED:
            raise ValueError(f'{where}topic {name!r} is a reserved command; rename the topic')
        if not name or name != name.strip():
            raise ValueError(f'{where}topic {name!r}: use a nonempty name without leading or trailing whitespace')
        validate_topic_shape(cfg, name)
        topic_aliases(topic, name)
        caps.append((f'topics.{name}.maxBytes', topic.get('maxBytes', 0)))
    for field, value in caps:
        if isinstance(value, bool) or not isinstance(value, (int, float)):
            raise ValueError(f'{where}{field}: expected a number')


def diagnostic(value):
    """Keep a diagnostic on one line without changing ordinary Unicode."""
    text = str(value).replace('\u2028', r'\u2028').replace('\u2029', r'\u2029')
    return ''.join(f'\\x{ord(c):02x}' if unicodedata.category(c) == 'Cc' else c
                   for c in text).encode('utf-8', 'backslashreplace').decode('utf-8')


def resolve(name):
    """Check the physical boundary, even with an external configuration."""
    path = Path(ROOT, name.replace('\\', '/')).resolve()
    root = Path(os.path.realpath(ROOT))
    prefix = Path(*path.parts[:len(root.parts)])
    # A case-insensitive volume may preserve the spelling of an absolute alias.
    if prefix != root and not (prefix.exists() and prefix.samefile(root)):
        raise ValueError(f'{name}: outside repo')
    return root / path.relative_to(prefix)


def read_text(name, *, newline=None):
    path = resolve(name)
    if not stat.S_ISREG(path.stat().st_mode):
        raise ValueError(f'{name}: expected a regular file')
    try:
        with path.open(encoding='utf-8', newline=newline) as stream:
            return stream.read()
    except UnicodeDecodeError as error:
        raise ValueError(f'{name}: invalid UTF-8: {error}') from error


def frontmatter_end(lines):
    """Return the end of a closed leading frontmatter envelope, without parsing YAML."""
    if not lines or lines[0].lstrip('\ufeff').rstrip(' \t\r') != '---':
        return 0
    for i in range(1, len(lines)):
        if lines[i].rstrip(' \t\r') in ('---', '...'):
            return i + 1
    # A leading thematic break without a closing delimiter is ordinary Markdown.
    return 0


def page_description(lines):
    """Read a supported single-line YAML string from a closed envelope."""
    end = frontmatter_end(lines)
    for index in range(1, end - 1):
        match = re.match(r'^description:[ \t]+(.*)$', lines[index])
        if not match:
            continue
        for following in lines[index + 1:end - 1]:
            if not following.strip() or following.lstrip().startswith('#'):
                continue
            if following.startswith((' ', '\t')):
                return ''
            break
        value = match.group(1).strip(' \t\r')
        if value.startswith(('"', "'")):
            if value[0] == '"':
                try:
                    result, end_value = json.JSONDecoder().raw_decode(value)
                except ValueError:
                    return ''
            else:
                quoted = re.match(r"'((?:[^']|'')*)'", value)
                if not quoted:
                    return ''
                result, end_value = quoted.group(1).replace("''", "'"), quoted.end()
            if not re.fullmatch(r'(?:[ \t]+(?:#.*)?)?', value[end_value:]):
                return ''
        else:
            result = re.split(r'[ \t]+#', value, maxsplit=1)[0].strip(' \t')
            if (not result or result[0] in '[]{},#&*!|>%@`'
                    or re.match(r'^[-?:](?:[ \t]|$)', result)
                    or re.search(r':(?:[ \t]|$)', result)
                    or result.lower() in ('~', 'null')):
                return ''
        if any(unicodedata.category(c) in ('Cc', 'Cs', 'Zl', 'Zp') and c != '\t' for c in result):
            return ''
        return result
    return ''


def topic_description(topic):
    try:
        if 'description' in topic:
            return diagnostic(topic['description'])
        return page_description(read_text(topic['sources'][0]['path']).split('\n'))
    except (OSError, ValueError, RuntimeError, TypeError, LookupError, AttributeError):
        return ''


HEAD = re.compile(r'^ {0,3}(#{1,6})([ \t].*)?$')
FENCE = re.compile(r'^ {0,3}(`{3,}|~{3,})')
BLOCK_HTML = re.compile(r'^ {0,3}</?(?:address|article|aside|base|basefont|blockquote|body|caption|center|col|colgroup|dd|details|dialog|dir|div|dl|dt|fieldset|figcaption|figure|footer|form|frame|frameset|h[1-6]|head|header|hr|html|iframe|legend|li|link|main|menu|menuitem|nav|noframes|ol|optgroup|option|p|param|search|section|summary|table|tbody|td|tfoot|th|thead|title|tr|track|ul)(?:\s|/?>|$)', re.I)
LIST_MARKER = re.compile(r'^ {0,3}(?:[-+*]|[0-9]{1,9}[.)])(?:[ \t]+|$)')
THEMATIC_BREAK = re.compile(r' {0,3}([-*_])(?:[ \t]*\1){2,}[ \t]*')
HTML_ATTRIBUTE = r"[A-Za-z_:][A-Za-z0-9_.:-]*(?:[ \t\r\n]*=[ \t\r\n]*(?:[^ \t\r\n\"'=<>`]+|'[^']*'|\"[^\"]*\"))?"
HTML_TAG = re.compile(r'</[A-Za-z][A-Za-z0-9-]*[ \t\r\n]*>|<[A-Za-z][A-Za-z0-9-]*(?:[ \t\r\n]+' + HTML_ATTRIBUTE + r')*[ \t\r\n]*/?>')


def list_item_indent(item):
    prefix = item[0].rstrip(' \t')
    padding = len(item[0].expandtabs(4)) - len(prefix)
    return len(prefix) + (padding if 1 <= padding <= 4 else 1)


def opening_fence(line):
    mark = FENCE.match(line)
    if mark and (mark[1][0] == '~' or '`' not in line[mark.end():]):
        return mark[1]


def closes_fence(line, fence):
    mark = FENCE.match(line)
    return mark and mark[1].startswith(fence) and not line[mark.end():].strip(' \t')


def headings(lines, frontmatter=False):
    return iter(page_headings('\n'.join(lines), frontmatter))


@functools.lru_cache(maxsize=16)
def page_headings(text, frontmatter):
    """Cache offsets when several topics select different parts of one page."""
    lines = text.split('\n')
    start = frontmatter_end(lines) if frontmatter else 0
    return tuple(scan_headings(lines, start))


def scan_headings(lines, start):
    """Only top-level ATX headings can start or end a routed section."""
    fence = html_end = None
    list_indent = 0
    paragraph = False
    for i in range(start, len(lines)):
        line = lines[i]
        if i == 0 and line.startswith('\ufeff'):
            line = line[1:]
        if fence:
            if closes_fence(line, fence):
                fence = None
            continue
        if html_end is not None:
            if (html_end and re.search(html_end, line, re.I)) or (not html_end and not line.strip()):
                html_end = None
            continue
        if not line.strip():
            paragraph = False
            continue
        # A list's indented blocks, including open fences, end on dedent.
        indent = len(line) - len(line.lstrip(' '))
        if list_indent and (indent >= list_indent or line.startswith('\t')):
            continue
        # A wrapped paragraph can continue a list item without indentation.
        continuation = list_indent if paragraph else 0
        list_indent = 0
        item = LIST_MARKER.match(line)
        if item and not THEMATIC_BREAK.fullmatch(line):
            list_indent = list_item_indent(item)
            paragraph = bool(line[item.end():].strip())
            continue
        fence = opening_fence(line)
        if fence:
            paragraph = False
            continue
        if line.lstrip(' ').startswith('<') and indent <= 3:
            tag = re.match(r'^ {0,3}<(pre|script|style|textarea)(?:\s|>|$)', line, re.I)
            if tag:
                html_end = r'</' + tag[1] + r'\s*>'
            elif re.match(r'^ {0,3}(?:<!--|<\?|<![A-Z]|<!\[CDATA\[)', line):
                html_end = (r'-->' if line.lstrip().startswith('<!--') else r'\?>' if line.lstrip().startswith('<?')
                            else r'\]\]>' if line.lstrip().startswith('<![CDATA[') else '>')
            elif BLOCK_HTML.match(line) or (not paragraph and HTML_TAG.fullmatch(line.strip())):
                html_end = ''
            if html_end is not None:
                if html_end and re.search(html_end, line, re.I):
                    html_end = None
                paragraph = False
                continue
        heading = HEAD.match(line)
        paragraph = not heading
        if paragraph and not line.lstrip().startswith('>'):
            list_indent = continuation
        if heading:
            title = re.sub(r'[ \t]#+$', '', (heading[2] or '').rstrip()).strip()
            yield i, len(heading[1]), title


def spelling_hint(value, choices):
    choices = list(choices)
    folded = value.casefold()
    matches = [name for name in choices if name.casefold() == folded]
    if len(matches) != 1:
        matches = difflib.get_close_matches(value, choices, 1)
    return f' (did you mean {matches[0]!r}?)' if matches else ''


def select_section(src, strip_default=False, read=read_text):
    """Return original line offset, selected lines and active headings."""
    frontmatter = src.get('frontmatter', False)
    if not isinstance(frontmatter, bool):
        raise ValueError(f'{src["path"]}: frontmatter: expected a boolean')
    strip = src.get('stripFrontmatter', strip_default)
    if not isinstance(strip, bool):
        where = f'{src["path"]}: ' if 'stripFrontmatter' in src else ''
        raise ValueError(f'{where}stripFrontmatter: expected a boolean')
    frontmatter = frontmatter or strip
    lines = read(src['path']).split('\n')
    if 'heading' not in src:
        start = frontmatter_end(lines) if strip else 0
        return start, lines[start:], None
    hs = list(headings(lines, frontmatter=frontmatter))
    hits = [(i, lv) for i, lv, t in hs if t == src['heading']]
    if len(hits) != 1:  # fail closed: a renamed or duplicated heading must not load the wrong text
        message = f'{src["path"]}: heading {src["heading"]!r} found {len(hits)}x'
        if hits:
            message += ' (lines ' + ', '.join(str(i + 1) for i, _ in hits) + ')'
        elif isinstance(src['heading'], str):
            counts = Counter(title for _, _, title in hs)
            message += spelling_hint(src['heading'], (title for title in counts if counts[title] == 1))
        raise ValueError(message)
    start, level = hits[0]
    end = next((i for i, lv, _ in hs if i > start and lv <= level), len(lines))
    return start, lines[start:end], hs


def trimmed(lines):
    """Join lines as stripped text, but keep a first line's code indentation (four columns or a tab)."""
    first = next((i for i, line in enumerate(lines) if line.strip()), len(lines))
    text = '\n'.join(lines[first:]).rstrip()
    return text if re.match(r' {0,3}\t| {4}', text) else text.lstrip()


def topic_sections(cfg, name, read=read_text):
    """Load and search must agree on whether the selected topic has content."""
    sources = cfg['topics'][name]['sources']
    has_content = False
    for src in sources:
        start, lines, found = select_section(src, cfg.get('stripFrontmatter', False), read)
        # Neither the source marker nor a selected heading alone supplies a body.
        body = lines[1:] if 'heading' in src else lines
        has_content = has_content or any(line.lstrip('\ufeff').strip() for line in body)
        yield src, start, lines, found
    if not has_content:
        paths = ', '.join(src['path'] for src in sources)
        raise ValueError(f'empty topic {name!r}: check the selected content in {paths}')


def render_section(section):
    src, _, lines, _ = section
    label = src['path'] + (f' § {src["heading"]}' if 'heading' in src else '')
    return f'<!-- {label} -->\n{trimmed(lines)}'


def loss_hint(cfg, sections, text, read):
    """Report literal evidence, without assuming another occurrence was moved."""
    local = {src['path']: src for src, *_ in sections}
    sources = dict(local)
    if cfg:
        for topic in cfg['topics'].values():
            for src in topic['sources']:
                sources.setdefault(src['path'], src)
    incomplete = False
    for path, src in sources.items():
        try:
            lines = read(path).split('\n')
        except (OSError, ValueError, RuntimeError):
            incomplete = True
            continue
        line = next((i for i, value in enumerate(lines) if text in value), None)
        if line is None:
            continue
        front = src.get('frontmatter') or src.get('stripFrontmatter', cfg and cfg.get('stripFrontmatter'))
        heading = next((title for i, _, title in reversed(page_headings('\n'.join(lines), bool(front)))
                        if i <= line), None)
        location = f'{path}:{line + 1}' + (f' under {heading!r}' if heading else '')
        reason = 'outside selected range' if path in local else 'in another document'
        return f'{reason} (found at {location})'
    if incomplete or not cfg:
        return 'not found in readable topic sources'
    return 'possibly deleted or edited (not found in configured documents)'


def required_errors(topic, sections, read, cfg=None):
    required = topic.get('required', [])
    if not isinstance(required, list) or any(
            not isinstance(t, str) or not t.strip() or '\n' in t or '\r' in t for t in required):
        raise ValueError('required: expected a list of nonempty single-line strings')
    if not required:
        return []
    bodies = [trimmed(lines) for _, _, lines, _ in sections]
    errors = []
    for text in required:
        if any(text in body for body in bodies):
            continue
        errors.append(f'missing required text {text!r}: {loss_hint(cfg, sections, text, read)}')
    return errors


def terms(text):
    # Character pairs allow unsegmented CJK queries without a dictionary.
    for word in re.findall(r'[一-鿿ぁ-ヿ가-힣]+|[^\W一-鿿ぁ-ヿ가-힣]+', text.casefold()):
        if len(word) > 1 and re.match('[一-鿿ぁ-ヿ가-힣]', word):
            yield from (word[i:i+2] for i in range(len(word)-1))
        else:
            yield word


def recommendations(cfg, args, read):
    if len(args) != 1 or not args[0].strip():
        raise ValueError('--suggest requires one nonempty query')
    query = list(dict.fromkeys(terms(args[0])))
    long_prompt = len(args[0].split()) >= 5
    # Keep literal single-word lookups possible, including names like "if".
    common = set('a an and are as at be both by do else for from if in is it its of on or that the then this to with'.split())
    query = [term for term in query if term not in common] or query
    documents, frequency = [], Counter()
    for name, topic in cfg['topics'].items():
        validate_topic_shape(cfg, name)
        sections = list(topic_sections(cfg, name, read))
        parts = list(map(render_section, sections))
        body = Counter()
        titles = set()
        for src, start, lines, hs in sections:
            body.update(terms(trimmed(lines)))
            if hs is None:
                hs = headings(lines, frontmatter=src.get('frontmatter', False))
                start = 0
            for i, _, title in hs:
                if start <= i < start + len(lines):
                    titles.update(terms(title))
        description = topic.get('description')
        if description is None:
            description = page_description(read(topic['sources'][0]['path']).split('\n'))
        metadata = set(terms(str(description))) | titles
        labels = set(terms(' '.join([name, *topic_aliases(topic, name)])))
        hits = [t for t in query if t in labels or t in metadata or t in body]
        frequency.update(hits)
        matches = {t: (body[t], t in metadata, t in labels) for t in hits}
        documents.append((name, len('\n\n'.join(parts).encode()), sum(body.values()), matches))

    # Prefer a complete kernel match to partial hits in unrelated guides.
    if len(query) > 1 and frequency and not any(len(d[3]) == len(query) for d in documents):
        try:
            rules = read(cfg.get('rootInstructions', 'AGENTS.md'))
        except (OSError, ValueError, RuntimeError):
            rules = ''
        if any(set(query).issubset(terms(line)) for line in rules.splitlines()):
            return []

    count = len(documents)
    average = sum(d[2] for d in documents) / max(count, 1) or 1
    ranked = []
    for name, size, length, hits in documents:
        # Long prompts often share incidental words with a large manual.
        prose_only = not any(meta or label for _, meta, label in hits.values())
        if not hits or (long_prompt and 4 * len(hits) < len(query) and prose_only):
            continue
        scores = {}
        for term, (tf, metadata, label) in hits.items():
            # BM25 body score with explicit boosts for curated routing signals.
            weight = math.log((count + 1) / (frequency[term] + 0.5))
            bm25 = tf * 2.2 / (tf + 1.2 * (0.25 + 0.75 * length / average))
            scores[term] = weight * (bm25 + 3 * metadata + 6 * label)
        ranked.append((scores, name, size))
    # Re-score uncovered terms so repeated examples in a manual cannot
    # overwhelm the next guide once its other terms have been explained.
    best, covered = [], set()

    def marginal(row):
        relevance = sum(value for key, value in row[0].items() if key not in covered)
        return relevance / math.sqrt(max(row[2], 1024))

    # Ignore weak residual matches after selecting the strongest guide.
    minimum = 0
    if long_prompt:
        minimum = max(map(marginal, ranked), default=0) * 0.2
    while ranked and len(best) < 3:
        row = max(ranked, key=marginal)
        if not marginal(row) or marginal(row) < minimum:
            break
        best.append(row)
        covered.update(row[0])
    return best


def suggest(cfg, args):
    best = recommendations(cfg, args, functools.lru_cache(maxsize=None)(read_text))
    for hits, name, size in best:
        print(f"{diagnostic(name):18} {size:6} B  matched: {', '.join(hits)}")
    if best:
        print(f"Context cost: {sum(row[2] for row in best) + 2 * (len(best)-1)} B")
    return 0


def pack(cfg, args):
    budget = None
    if '--budget' in args:
        if len(args) < 2 or args.index('--budget') != len(args) - 2 or not re.fullmatch('[0-9]+', args[-1]):
            raise ValueError('--budget requires a nonnegative byte count after the topics')
        budget = int(args[-1])
        args = args[:-2]
    if not args:
        raise ValueError('--pack requires at least one topic')
    read = functools.lru_cache(maxsize=None)(read_text)
    if args[0] == '--suggest' and '--suggest' not in cfg['topics']:
        args = [name for _, name, _ in recommendations(cfg, args[1:], read)]
        if not args:
            print('No topic recommended. Check the shared rules or select topics manually.', file=sys.stderr)
            return 0
        print('Recommended: ' + ', '.join(map(diagnostic, args)), file=sys.stderr)
    original, packed = [], []
    for name in args:
        if name not in cfg['topics']:
            raise ValueError(f'unknown topic {name!r}')
        validate_topic_shape(cfg, name)
        sections = list(topic_sections(cfg, name, read))
        errors = required_errors(cfg['topics'][name], sections, read)
        if errors:
            raise ValueError(f'{name}: ' + ', '.join(errors))
        # A topic must still be readable in order. Reuse a parent section
        # for consecutive children only when their original offsets increase.
        cursor, offset = 0, 0
        for section in sections:
            src, start, lines, _ = section
            original.append(render_section(section))
            path, end = resolve(src['path']), start + len(lines)
            for i in range(cursor, len(packed)):
                other, left, right, _ = packed[i]
                if path != other or (i == cursor and start < offset):
                    continue
                if left <= start and end <= right:
                    break
                if start <= left and right <= end:
                    # A whole page may subsume several consecutive siblings.
                    j = i + 1
                    while j < len(packed):
                        other, following, stop, _ = packed[j]
                        if other != path or following < right or stop > end:
                            break
                        right = stop
                        j += 1
                    packed[i:j] = [(path, start, end, section)]
                    break
            else:
                i = len(packed)
                packed.append((path, start, end, section))
            cursor, offset = i, start
    output = ('\n\n'.join(render_section(entry[3]) for entry in packed) + '\n').encode('utf-8')
    size = len(output)
    before = len(('\n\n'.join(original) + '\n').encode('utf-8'))
    if budget is not None and size > budget:
        raise ValueError(f'context budget exceeded: required {size} B, budget {budget} B, excess {size-budget} B')
    print(f'Original {before} B, packed {size} B, saved {before-size} B ({1-size/before:.1%})', file=sys.stderr)
    sys.stdout.buffer.write(output)
    return 0


def diff_topics(cfg, args):
    if len(args) != 1 or not args[0] or args[0].startswith('-'):
        raise ValueError('--diff requires one Git revision')

    def git(*command):
        result = subprocess.run(['git', *command], cwd=ROOT, capture_output=True)
        if result.returncode:
            raise ValueError(result.stderr.decode('utf-8', 'replace').strip() or 'Git comparison failed')
        return result.stdout.decode('utf-8')

    commit = git('rev-parse', '--verify', args[0] + '^{commit}').strip()

    @functools.lru_cache(maxsize=None)
    def historical(name):
        path = posixpath.normpath(name.replace('\\', '/'))
        if path.startswith(('/', '../')) or path == '..' or os.path.isabs(path):
            raise ValueError(f'{name}: expected a repository-relative path for --diff')
        tree = git('ls-tree', '-z', commit, '--', ':(literal)' + path)
        if not tree.startswith('100'):
            raise ValueError(f'{name}: missing or not a regular file at {commit[:12]}')
        blob = tree.split('\t', 1)[0].split()[-1]
        return git('cat-file', 'blob', blob).replace('\r\n', '\n').replace('\r', '\n')

    old = load_cfg(historical(Path(CFG_PATH).relative_to(ROOT).as_posix()))
    current = functools.lru_cache(maxsize=None)(read_text)

    def selected(config, name, read):
        if name not in config['topics']:
            return []
        validate_topic_shape(config, name)
        return list(topic_sections(config, name, read))

    def rendered(sections):
        return '\n\n'.join(map(render_section, sections)).split('\n') if sections else []

    changes = []
    for name in cfg['topics']:
        validate_topic_shape(cfg, name)
    for name in dict.fromkeys([*old['topics'], *cfg['topics']]):
        before = selected(old, name, historical)
        after = selected(cfg, name, current)
        previous = rendered(before)
        present = rendered(after)
        if previous == present:
            continue
        # Inspect the baseline even when a change also drops its contract.
        bodies = [trimmed(lines) for _, _, lines, _ in before]
        remaining = [trimmed(lines) for _, _, lines, _ in after]
        required = old['topics'].get(name, {}).get('required', [])
        if not isinstance(required, list):
            raise ValueError(f'{name}: invalid historical required list')
        snippets = [t for t in required if isinstance(t, str) and any(t in body for body in bodies)]
        for body in bodies:
            snippets.extend(re.findall(r'(?<!`)`([^`\n]*[ \t][^`\n]*)`(?!`)', body))
        for text in dict.fromkeys(snippets):
            if text.strip() and not any(text in body for body in remaining):
                hint = loss_hint(cfg, after, text, current)
                changes.append(diagnostic(f'{name}: lost {text!r}: {hint}'))
        changes.extend(difflib.unified_diff(previous, present, f'{commit[:12]}/{diagnostic(name)}',
                                            f'working/{diagnostic(name)}', lineterm=''))
    if changes:
        print('\n'.join(changes))
    return 0


def first_match(query, cfg, topic_name):
    """Keep the first match but validate every source before returning it."""
    match = None
    for src, start, lines, found in topic_sections(cfg, topic_name):
        if match is not None:
            continue
        index = next((i for i, line in enumerate(lines) if query in line), None)
        if index is None:
            continue
        name = src['path'].replace('\\', '/')
        if '..' in name.split('/') or os.path.isabs(name):
            name = resolve(name).relative_to(ROOT).as_posix()
        if found is None:
            found = [(start + i, level, text) for i, level, text in
                     headings(lines, frontmatter=start == 0 and src.get('frontmatter', False))]
        title = ''
        for i, _, text in found:
            if i > start + index:
                break
            if i >= start:
                title = '  ' + text
        match = f'{name}:{start + index + 1}{title}'
    return match


def relative_pattern(pattern):
    pattern = pattern.replace('\\', '/')
    while pattern.startswith('./'):
        pattern = pattern[2:]
    return pattern


def history_index(text, directory):
    """Separate local Markdown destinations from literal paths in the index."""
    links = set()

    def destination(match):
        target = match[1] or match[2]
        path = re.split(r'[?#]', target, maxsplit=1)[0]
        if path and not re.match(r'^(?:/|[a-zA-Z][\w+.-]*:)', path):
            links.add(posixpath.normpath(posixpath.join(directory, unquote(path))))
        return ' '

    plain = re.sub(r'(?m)(?:\[[^\]\n]*\]\(|^ {0,3}\[[^\]\n]+\]:)[ \t]*'
                   r'(?:<([^>\n]+)>|((?:[^\s()]|\([^()\n]*\))+))', destination, text)
    # A reference link's label can name a different file from its destination.
    return links, re.sub(r'\[[^\]\n]*\]\[[^\]\n]*\]', ' ', plain)


def mentions_path(text, path):
    def boundary(char, punctuation):
        return (char.isspace() or char in punctuation or
                (not char.isascii() and unicodedata.category(char).startswith('P')))

    start = text.find(path)
    while start >= 0:
        left = start - 2 if text.endswith('./', 0, start) else start
        end = start + len(path)
        before = text[left - 1] if left else ' '
        after = text[end:end + 1] or ' '
        if after == '.' and (end + 1 == len(text) or text[end + 1].isspace()):
            after = ' '
        if boundary(before, "'\"`[({<|*") and boundary(after, "'\"`])}>|*,:;!?"):
            return True
        start = text.find(path, start + 1)
    return False


def orphans(cfg):
    """Find wiki pages, historical records and nested instructions with no route."""
    @functools.lru_cache(maxsize=None)
    def entries(directory):
        return set(os.listdir(directory))

    def disk_path(name):
        # resolve() may retain the caller's case while os.walk reports the disk spelling.
        path = resolve(name)
        parent = Path(ROOT)
        for part in path.relative_to(ROOT).parts:
            child = parent / part
            names = entries(parent)
            if part not in names:
                if not child.exists():
                    return path
                child = next((parent / n for n in names if n.casefold() == part.casefold()
                              and child.samefile(parent / n)), child)
            parent = child
        return parent

    wiki = disk_path(cfg.get('wikiDir', 'wiki'))
    history = disk_path(cfg.get('historyDir', str(wiki / 'history')))
    router = cfg.get('routerFile', str(wiki / 'README.md'))
    index_path = disk_path(router)
    links, plain = history_index(read_text(router), index_path.parent.relative_to(ROOT).as_posix())
    exempt = {index_path, disk_path(cfg.get('rootInstructions', 'AGENTS.md'))}
    routed = set()
    for topic in cfg['topics'].values():
        for src in topic['sources']:
            try:
                routed.add(disk_path(src['path']))
            except (OSError, ValueError, RuntimeError):
                continue  # Rendering reports the invalid source.
    allowed = [relative_pattern(key) for key in cfg.get('unrouted', {})]
    skip = cfg.get('skipDirs', [])
    if not isinstance(skip, list) or not all(isinstance(p, str) for p in skip):
        raise ValueError('skipDirs: expected a list of strings')
    patterns = [relative_pattern(p).rstrip('/') for p in skip]
    ignored = {'node_modules', 'dist', 'build', 'vendor', 'target'}

    def matches(path, patterns):
        name = path.relative_to(ROOT).as_posix()
        return any(name == pat or fnmatch.fnmatchcase(name, pat) for pat in patterns)

    def skipped(path):
        if wiki == path or wiki in path.parents:
            return False
        while path != Path(ROOT):
            if path.name.startswith('.') or path.name in ignored or matches(path, patterns):
                return True
            path = path.parent
        return False

    def report(error):
        raise error

    for directory, dirs, files in os.walk(ROOT, onerror=report):
        base = Path(directory)
        dirs[:] = [d for d in dirs if d != '.git' and
                   (base / d in wiki.parents or not skipped(base / d))]
        if skipped(base):
            continue
        for name in files:
            if not name.lower().endswith('.md'):
                continue
            path = base / name
            if path in exempt or matches(path, allowed):
                continue
            rel = path.relative_to(ROOT).as_posix()
            if history in path.parents:
                short = os.path.relpath(path, wiki).replace(os.sep, '/')
                if rel not in links and not mentions_path(plain, short) and not mentions_path(plain, rel):
                    yield f'{rel}: history file not indexed in {router}'
            elif wiki in path.parents or name.lower() == 'agents.md':
                if resolve(rel) not in routed:
                    kind = 'wiki page' if wiki in path.parents else 'scoped instructions'
                    yield f'{rel}: {kind} no topic loads'


# Equal-length backtick runs can span lines within a paragraph.
CODE_OR_COMMENT = re.compile(r'\\[\\`<]|(?<!`)(`+)(?!`).*?(?<!`)\1(?!`)|<!--', re.S)


def visible_fragments(text, comment):
    """Yield text outside comments and return whether a comment remains open."""
    while text:
        if comment:
            _, end, text = text.partition('-->')
            comment = not end
            continue
        opener = next((m for m in CODE_OR_COMMENT.finditer(text) if m[0] == '<!--'), None)
        if not opener:
            yield text
            break
        yield text[:opener.start()]
        text = text[opener.end():]
        comment = True
    return comment


def kernel_listings(rules):
    """Keep visible fragments separate so comments cannot splice a topic name."""
    fence = None
    indents = [0]
    comment = False
    paragraph = []
    # Preserve CR/LF inside topic names and treat Unicode separators as text.
    for line in io.StringIO(rules.lstrip('\ufeff'), newline=''):
        content = line.rstrip('\r\n').expandtabs(4)
        leading = len(content) - len(content.lstrip(' '))
        blank = leading == len(content)
        if fence and (blank or leading >= indents[-1]):
            if closes_fence(content[indents[-1]:], fence):
                fence = None
            continue
        fence = None
        depth = len(indents) - 1
        while leading < indents[depth]:
            depth -= 1
        content = content[indents[depth]:]
        if paragraph and (blank or LIST_MARKER.match(content) or opening_fence(content)
                          or THEMATIC_BREAK.fullmatch(content) or HEAD.match(content)
                          or content.lstrip(' ').startswith(('>', '<!--'))):
            comment = yield from visible_fragments(''.join(paragraph), False)
            paragraph.clear()
        if comment:
            comment = yield from visible_fragments(line, True)
            continue
        if blank:
            continue
        # Wrapped prose can continue a list item without indentation.
        if not paragraph:
            del indents[depth + 1:]
            while (item := LIST_MARKER.match(content)) and not THEMATIC_BREAK.fullmatch(content):
                width = list_item_indent(item)
                indents.append(indents[-1] + width)
                content = content[width:]
            fence = opening_fence(content)
            if fence:
                continue
            if HEAD.match(content):
                comment = yield from visible_fragments(line, False)
                continue
        paragraph.append(line)
    yield from visible_fragments(''.join(paragraph), comment)


def budget_advice(sources, parts, excess):
    seen = {}
    for i, source in enumerate(sources):
        first = seen.setdefault(json.dumps(source, sort_keys=True), i)
        # Removing one repeated block also removes its two separating newlines.
        if first != i and len(parts[i].encode('utf-8')) + 2 >= excess:
            return f'Duplicate source: {source["path"]} (sources[{first}], sources[{i}])'
    return 'split the content'


def check(cfg):
    validate_check(cfg)
    errors = []
    budgets = cfg.get('budgets', {})

    def measure(name, parts, cap, sources=()):
        size = len('\n\n'.join(parts).encode('utf-8'))
        print(f'{diagnostic(name):18} {size:6} B  (cap {cap})')
        if size > cap:
            advice = budget_advice(sources, parts, size - cap)
            errors.append(f'{name} {size} B > {cap} ({advice})')

    kernel = cfg.get('rootInstructions', 'AGENTS.md')
    rules = read_text(kernel, newline='')  # Count the original line endings in the file budget.
    measure(kernel, [rules], budgets.get('rootInstructionsMaxBytes', 8192))
    read = functools.lru_cache(maxsize=None)(read_text)
    listings = tuple(kernel_listings(rules))
    for name, topic in cfg['topics'].items():
        spelling = f'`{name}`'
        if not any(spelling in part for part in listings):
            errors.append(f'{name}: not listed in {kernel}. Add {spelling} in backticks '
                          'outside HTML comments and fenced code.')
        try:
            sections = list(topic_sections(cfg, name, read))
            errors.extend(f'{name}: {error}' for error in required_errors(topic, sections, read, cfg))
            parts = list(map(render_section, sections))
        except (ValueError, OSError, RuntimeError) as error:
            errors.append(f'{name}: {error}')
            continue
        cap = topic.get('maxBytes', budgets.get('defaultTopicMaxBytes', 16384))
        measure(name, parts, cap, topic['sources'])
    errors.extend(orphans(cfg))
    for error in errors:
        print('FAIL', diagnostic(error))
    print(f'{len(errors)} problem(s)' if errors else 'ok')
    return int(bool(errors))


def run(args):
    if args == ['--version']:
        print(f'agents-context-router {VERSION}')
        return 0
    help_requested = args in (['--help'], ['-h'])
    try:
        cfg = load_cfg()
    except (ValueError, OSError):
        if not help_requested:
            raise
        print(USAGE)
        return 0
    topics = cfg['topics']
    if help_requested and args[0] not in topics:
        print(USAGE)
        return 0
    if args == ['list']:
        for name, topic in topics.items():
            print(f'{diagnostic(name):18} {topic_description(topic)}')
        return 0
    if args[0] == '--suggest' and '--suggest' not in topics:
        return suggest(cfg, args[1:])
    if args[0] == '--pack' and '--pack' not in topics:
        return pack(cfg, args[1:])
    if args[0] == '--diff' and '--diff' not in topics:
        return diff_topics(cfg, args[1:])
    if args == ['check']:
        return check(cfg)
    # Buffer results so a bad final source never produces a partial task context.
    results = []
    if args[0] == '--find' and '--find' not in topics:
        if len(args) != 2 or not args[1]:
            raise ValueError('--find requires one nonempty query')
        for name in topics:
            validate_topic_shape(cfg, name)
            match = first_match(args[1], cfg, name)
            if match is not None:
                results.append(f'{diagnostic(name)}  {diagnostic(match)}')
        if results:
            print('\n'.join(results))
    else:
        removed = [a for a in args if a in OLD_FLAGS and (a not in topics or args[0] in ('list', 'check'))]
        if removed:
            migration(removed)
        for name in args:
            if name not in topics:
                hint = spelling_hint(name, (key for key in topics if key not in RESERVED))
                print(f'unknown topic {name!r}; rerun this script with list{hint}', file=sys.stderr)
                return 1
            validate_topic_shape(cfg, name)
            results.extend(map(render_section, topic_sections(cfg, name)))
        print('\n\n'.join(results))
    return 0


def main(argv):
    sys.stdout.reconfigure(encoding='utf-8')
    sys.stderr.reconfigure(encoding='utf-8')
    args = argv[1:] or ['list']
    try:
        return run(args)
    except BrokenPipeError:
        raise
    except (OSError, ValueError, RuntimeError) as error:
        print('FAIL', diagnostic(error), file=sys.stdout if args == ['check'] else sys.stderr)
        return 1


if __name__ == '__main__':
    try:
        status = main(sys.argv)
        sys.stdout.flush()
    except BrokenPipeError:
        # The reader closed the pipe early, as `| head` does. Leave quietly with the status a shell
        # gives SIGPIPE, and point stdout elsewhere so that exiting does not flush into the pipe again.
        os.dup2(os.open(os.devnull, os.O_WRONLY), sys.stdout.fileno())
        status = 141
    sys.exit(status)
