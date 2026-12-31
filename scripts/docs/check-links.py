#!/usr/bin/env python3
"""Check local Markdown links in routed sources and the wiki.

Keep the Markdown parser from agents-context-router v0.2.1 here because
router 1.x checks routing separately from relative links.
"""
import json
import os
import re
import sys
from html import unescape
from html.entities import html5
from urllib.parse import unquote

ROOT = os.path.realpath(os.environ.get('AI_CONTEXT_ROOT') or os.path.join(os.path.dirname(__file__), '../..'))
CFG_PATH = os.environ.get('AI_CONTEXT_CONFIG') or os.path.join(ROOT, 'wiki', 'ai-context.json')

LINK_FENCE = re.compile(r'^ {0,3}(`{3,}|~{3,})')
BLOCK_HTML = re.compile(r'^ {0,3}</?(?:address|article|aside|base|basefont|blockquote|body|caption|center|col|colgroup|dd|details|dialog|dir|div|dl|dt|fieldset|figcaption|figure|footer|form|frame|frameset|h[1-6]|head|header|hr|html|iframe|legend|li|link|main|menu|menuitem|nav|noframes|ol|optgroup|option|p|param|search|section|summary|table|tbody|td|tfoot|th|thead|title|tr|track|ul)(?:\s|/?>|$)', re.I)
THEMATIC = re.compile(r' {0,3}(?:(?:\*[ \t]*){3,}|(?:-[ \t]*){3,}|(?:_[ \t]*){3,})')
LIST_MARKER = re.compile(r'^ {0,3}(?:[-+*]|[0-9]{1,9}[.)])(?:[ \t]+|$)')
CONTAINER_LEAD = re.compile(r'(?:[ \t>]|(?:[-+*]|[0-9]{1,9}[.)])(?=[ \t]|$))*')
BLOCK_HEADING = re.compile(r'^ {0,3}#{1,6}(?:[ \t]|$)')
TITLE = r'(?:"(?:\\.|[^"\\])*"|\'(?:\\.|[^\'\\])*\'|\((?:\\.|[^)\\])*\))'
HTML_ATTRIBUTE = r"[A-Za-z_:][A-Za-z0-9_.:-]*(?:[ \t\r\n]*=[ \t\r\n]*(?:[^ \t\r\n\"'=<>`]+|'[^']*'|\"[^\"]*\"))?"
HTML_TAG = re.compile(r'</[A-Za-z][A-Za-z0-9-]*[ \t\r\n]*>|<[A-Za-z][A-Za-z0-9-]*(?:[ \t\r\n]+' + HTML_ATTRIBUTE + r')*[ \t\r\n]*/?>')

PUNCTUATION = '!"#$%&\'()*+,-./:;<=>?@[\\]^_`{|}~'
BACKTICKS = re.compile(r'`+')
BLANK_LINE = re.compile(r'\n[ \t]*\n')
WHITESPACE = re.compile(r'[ \t\r\n]*')
INLINE_END = re.compile(r'(?:\s+' + TITLE + r')?\s*\)')
AUTOLINK = re.compile(r'<(?:[A-Za-z][A-Za-z0-9+.-]{1,31}:[^<>\x00-\x20]*|[A-Za-z0-9.!#$%&\'*+/=?^_`{|}~-]+@[A-Za-z0-9.-]+)>')
INLINE_HTML = re.compile(r'<!--(?:(?!-->)[\s\S])*-->|<\?[\s\S]*?\?>|<![A-Z][\s\S]*?>|<!\[CDATA\[[\s\S]*?\]\]>|' + HTML_TAG.pattern)
DEFINITION_START = re.compile(r'^ {0,3}\[((?:\\.|[^\]\\])+)\]:')
DEFINITION_END = re.compile(r'(?:(?=[ \t\n])[ \t]*(?:\n[ \t]*)?' + TITLE + r')?[ \t]*(?:\n|$)')


MARKDOWN_ESCAPE = re.compile(r'\\([' + re.escape(PUNCTUATION) + r'])|&(?:\#(?:[xX][0-9A-Fa-f]{1,6}|[0-9]{1,7})|[A-Za-z][A-Za-z0-9]{1,31});')


def decode_markdown_token(match):
    """Decode a Markdown escape or a complete, recognized character reference."""
    token = match.group()
    if match.group(1):
        return match.group(1)
    return unescape(token) if token.startswith('&#') or token[1:] in html5 else token


def markdown_unescape(value):
    return MARKDOWN_ESCAPE.sub(decode_markdown_token, value)


def destination(text, start, end=None):
    """Read an angle-wrapped or balanced bare Markdown destination."""
    end = len(text) if end is None else end
    start = WHITESPACE.match(text, start, end).end()
    angle = text[start:start + 1] == '<'
    pos, depth = start + angle, 0
    begin = pos
    while pos < end:
        char = text[pos]
        if char == '\\' and pos + 1 < end and text[pos + 1] in PUNCTUATION:
            pos += 2
            continue
        if angle:
            if char == '>':
                return text[begin:pos], pos + 1
            if char in '<\n':
                break
        else:
            if char.isspace() or (char == ')' and depth == 0):
                return (text[begin:pos], pos) if depth == 0 else None
            if char == '(':
                depth += 1
            elif char == ')':
                depth -= 1
        pos += 1
    if not angle and depth == 0:
        return text[begin:pos], pos
    return None


def reference_definition(text):
    """Read one complete definition and its exact consumed line count."""
    match = DEFINITION_START.match(text)
    found = destination(text, match.end()) if match and valid_label(match[1]) else None
    # Only <> may be empty; a definition needs a bare destination.
    if not found or (not found[0] and not text[:found[1]].endswith('>')) or BLANK_LINE.search(text, 0, found[1]):
        return None
    tail = DEFINITION_END.match(text, found[1], len(text))
    if tail:
        end = tail.end()
        return match[1], found[0], text.count('\n', 0, end) + (text[end - 1:end] != '\n')
    return None


def indent_prefix(text, minimum=None, start=0):
    """Return consumed characters and indentation columns without expanding text."""
    pos, column = 0, start
    while pos < len(text) and text[pos] in ' \t' and (minimum is None or column - start < minimum):
        column += 1 if text[pos] == ' ' else 4 - column % 4
        pos += 1
    return pos, column - start


def list_padding(content, marker, base=0):
    """Return marker prefix, list indentation, and any partially consumed tab."""
    start = re.match(r'^ {0,3}(?:[-+*]|[0-9]{1,9}[.)])', content).end()
    padding, columns = indent_prefix(content[start:marker.end()], start=base + start)
    if columns <= 4:
        return marker.end(), base + start + max(columns, 1), base + start + columns, 0
    first_columns = indent_prefix(content[start:start + 1], start=base + start)[1]
    return start + 1, base + start + 1, base + start + first_columns, first_columns - 1


def list_interrupts(content, marker):
    """A new list interrupts a paragraph only with content and start number 1."""
    if not content[marker.end():].strip():
        return False
    ordered = re.match(r'([0-9]{1,9})[.)]', content.lstrip())
    return not ordered or ordered[1].lstrip('0') == '1'


def title_continuations(lines):
    """A title continuation cannot consume a line starting a new block."""
    for line in lines:
        fence = LINK_FENCE.match(line)
        if (BLOCK_HEADING.match(line) or THEMATIC.fullmatch(line) or LIST_MARKER.match(line)
                or re.fullmatch(r' {0,3}(?:=+|-+)[ \t]*', line)
                or (fence and (fence[1][0] == '~' or '`' not in line[fence.end():]))
                or BLOCK_HTML.match(line)
                or re.match(r'^ {0,3}<(?:pre|script|style|textarea)(?:\s|>|$)', line, re.I)
                or re.match(r'^ {0,3}(?:<!--|<\?|<![A-Z]|<!\[CDATA\[)', line)):
            return
        yield line


def title_closed(line, closing):
    """Match a trailing title delimiter preceded by an even backslash run."""
    line = line.rstrip(' \t')
    if not line.endswith(closing):
        return False
    prefix = line[:-1]
    return (len(prefix) - len(prefix.rstrip('\\'))) % 2 == 0


def definition_candidate(lines, index, content, depth, list_indent):
    """Collect only a possible definition and its optional continuation title."""
    candidate = [content]
    def following():
        for following_index in range(index + 1, len(lines)):
            line = container_prefix(lines[following_index], list_indent)[0]
            quote = re.match(r'^(?: {0,3}>[ \t]?)+', line)
            end = quote.end() if quote else 0
            text = line[end:]
            if line[:end].count('>') != depth or not text.strip():
                return
            characters, columns = indent_prefix(text, list_indent)
            if columns < list_indent:
                return
            yield text[characters:]
    rest = iter(following())
    text = content
    # A label may span lines, but CommonMark limits it to 999 characters.
    while not DEFINITION_START.match(text) and len(text) <= 1002:
        if not text.lstrip().startswith('[') or ']' in re.sub(r'\\.', '', text):
            return None
        next_line = next(rest, None)
        if next_line is None:
            return None
        candidate.append(next_line)
        text = '\n'.join(candidate)
    match = DEFINITION_START.match(text)
    if not match or not valid_label(match[1]):
        return None
    if not text[match.end():].strip():
        next_line = next(rest, None)
        if next_line is not None:
            candidate.append(next_line)
            text = '\n'.join(candidate)
    definition = reference_definition(text)
    if not definition:
        found = destination(text, match.end())
        tail = text[found[1]:].lstrip() if found else ''
        if not tail.startswith(('"', "'", '(')):
            return None
        closing = ')' if tail[0] == '(' else tail[0]
        for next_line in title_continuations(rest):
            candidate.append(next_line)
            if title_closed(next_line, closing):
                break
        return reference_definition('\n'.join(candidate))
    # A title can start on the following line and span more than one line.
    title_rest = iter(title_continuations(rest))
    next_line = next(title_rest, None)
    if next_line is not None and next_line.lstrip().startswith(('"', "'", '(')):
        candidate.append(next_line)
        closing = ')' if next_line.lstrip()[0] == '(' else next_line.lstrip()[0]
        fragment = next_line.lstrip()[1:]
        while not title_closed(fragment, closing):
            next_line = next(title_rest, None)
            if next_line is None:
                break
            candidate.append(next_line)
            fragment = next_line
        extended = reference_definition('\n'.join(candidate))
        if extended:
            return extended
    return definition


def leading_quote(line, list_indent, open_lists=None):
    """Keep an outer quote's indentation ahead of a nested list quote.

    With open_lists, measure against the list opened inside those outer quotes.
    """
    if open_lists is not None:
        ends = [0]
        while True:
            token = re.match(r' {0,3}>[ \t]?', line[ends[-1]:])
            if not token:
                break
            ends.append(ends[-1] + token.end())
        # Try the deepest split first: k outer quotes, then a list's spaces, then another '>'.
        for depth in range(len(ends) - 1, 0, -1):
            space = re.match(r'[ \t]+(?=>)', line[ends[depth]:])
            inside = [width for width, quote_at in open_lists if quote_at == depth]
            if space and inside and indent_prefix(space.group())[1] >= inside[-1]:
                return ends[depth], [line[:ends[depth]]], inside[-1]
        return 0, [], list_indent
    match = re.match(r'^((?: {0,3}>[ \t]?)+)([ \t]+)>', line)
    if match and list_indent and indent_prefix(match[2])[1] >= list_indent:
        return match.end(1), [match[1]], list_indent
    return 0, [], list_indent


def container_prefix(line, list_indent, open_lists=None):
    """Put quote markers before list prefixes while retaining source offsets.

    Also return, per list marker, how many quote markers precede it and its content indent,
    and the length of the quote prefix. open_lists, as (indent, quote depth) pairs, lets
    leading quotes use the list opened inside them; list_indent is the list ahead of them.
    """
    pos, quotes, inner = leading_quote(line, list_indent, open_lists)
    if quotes:  # Spaces after the leading quotes belong to the list inside them.
        list_indent = inner
    lists, saw_list, saw_quote, nested, indentation, markers = [], False, False, False, 0, []
    while pos < len(line):
        start = pos
        pos += indent_prefix(line[pos:])[0]
        space = line[start:pos]
        indentation += indent_prefix(space)[1]
        if line[pos:pos + 1] == '>' and not (list_indent and not saw_list and not saw_quote and
                                             indentation >= list_indent + 4):
            nested |= saw_list or (list_indent > 0 and indentation >= list_indent)
            saw_quote = True
            end = pos + 1
            if line[end:end + 1] in (' ', '\t'):
                end += 1
            keep = indent_prefix(space, list_indent)[0] if list_indent and not lists and not saw_list else len(space)
            quotes.append(space[keep:] + line[pos:end])  # Columns past the list indent stay before the marker.
            lists.append(space[:keep])
            pos = end
        else:
            match = LIST_MARKER.match(line[pos:])
            if not match or (not saw_list and not quotes and indent_prefix(space)[1] >= 4):
                pos = start
                break
            end, width, _, extra = list_padding(line[pos:], match, len(line[:pos].expandtabs(4)))
            lists.append(space + line[pos:pos + end])
            markers.append((len(quotes), width))
            saw_list, pos = True, pos + end
            if extra or end < match.end():
                break
    return (''.join(quotes + lists) + line[pos:] if nested else line), nested, markers, len(''.join(quotes))


def block_regions(result, eligible):
    """Combine adjacent eligible lines belonging to the same paragraph."""
    offsets = [0]
    for ln in result:
        offsets.append(offsets[-1] + len(ln) + 1)
    regions, previous, ended = [], -2, True
    for index, starts, ends in eligible:
        end = offsets[index] + len(result[index])
        if index == previous + 1 and not starts and not ended:
            regions[-1] = (regions[-1][0], end, regions[-1][2])
        else:
            regions.append((offsets[index], end, index + 1))
        previous, ended = index, ends
    return regions


def open_indent(lists):
    """Return the content indent of the innermost open list item, or 0."""
    return lists[-1][0] if lists else 0


def markdown_text(lines):
    """Mask inactive Markdown contexts without changing line numbers."""
    # Expand tabs among leading container markers so block parsing only sees spaces.
    lines = [line[:CONTAINER_LEAD.match(line).end()].expandtabs(4) + line[CONTAINER_LEAD.match(line).end():]
             for line in lines]
    blank = lambda value: re.sub(r'[^\n]', ' ', value)
    result, definitions, eligible = [], [], []
    consumed, owner = 0, (0, 0)
    fence, raw = None, None
    paragraph, quote_depth = False, 0
    lists = []  # (content indent, quote depth it opened at) of open list items, innermost last.
    for line_index, ln in enumerate(lines):
        if line_index < consumed:
            result.append(blank(ln))
            continue
        column = indent_prefix(ln)[1]
        if re.match(r'[ \t]*>', ln) and any(not quote_at and width > column for width, quote_at in lists):
            # A quote marker left of an outer list item closes that item and everything inside it.
            lists = [(width, quote_at) for width, quote_at in lists if not quote_at and width <= column]
            if owner[1] > column:
                fence, raw = None, None
            if quote_depth:  # The quote inside the closed item ends; this line starts another.
                paragraph, quote_depth = False, 0
        outer = [width for width, quote_at in lists if not quote_at]  # Only these sit ahead of the quote markers.
        source = ln
        ln, nested, markers, quote_end = container_prefix(ln, outer[-1] if outer else 0, lists)
        quote = re.match(r'^(?: {0,3}>[ \t]?)+', ln)
        # The regex would read a moved list indent as the optional space after a bare '>'.
        prefix = quote_end if nested else quote.end() if quote else 0
        depth = ln[:prefix].count('>')
        if fence or raw is not None:
            block = ln if owner[0] else source  # A '>' inside a code block outside quotes is literal.
            inside = None
            if depth >= owner[0]:
                inside = (prefix if owner[0] == depth else
                          re.match(r'^(?: {0,3}>[ \t]?){' + str(owner[0]) + '}', block).end())
            rest = block[inside:] if inside is not None else ''
            # A list marker ahead of the quote starts a new item, which ends a block owned by the old quote.
            new_item = nested and markers and markers[0][0] < owner[0]
            if inside is not None and not new_item and not (
                    owner[1] and rest.strip() and indent_prefix(rest)[1] < owner[1]):
                ln, prefix, depth = block, inside, owner[0]
            else:
                fence, raw, paragraph = None, None, False
        content = ln[prefix:]
        indentation = indent_prefix(content)[1]
        base_column, extra_indent = 0, 0
        reopened = bool(nested and markers and markers[0][0] < depth)  # An item opened before its quote.
        if reopened and not (fence or raw is not None):
            paragraph, quote_depth = False, markers[0][0]  # The new item's quote is a new quote.
        lazy = None
        if paragraph and depth < quote_depth and content.strip():
            # A lazy line keeps the quote open but sits outside the lists opened inside it.
            lazy = lists
            lists = [(width, quote_at) for width, quote_at in lists if quote_at <= depth]
        elif depth != quote_depth:
            if not nested:
                # Leaving a quote keeps the items around it; entering one closes the items it interrupts.
                keep = depth if depth < quote_depth else quote_depth - 1
                lists = [(width, quote_at) for width, quote_at in lists if quote_at <= keep]
            paragraph, quote_depth = False, depth
        sibling = indentation < open_indent(lists) or lazy is not None
        if sibling and content.strip():
            if lazy is None and paragraph:
                lazy = lists  # Restored if the line continues the paragraph.
            lists = [(width, quote_at) for width, quote_at in lists if width <= indentation]
        list_indent = open_indent(lists)
        if list_indent:
            characters, columns = indent_prefix(content, list_indent)
            if columns >= list_indent:
                prefix += characters
                base_column, extra_indent = columns, columns - list_indent
                content = ln[prefix:]
        # A marker moved after the quotes can join the quoted text into a false thematic break.
        thematic = THEMATIC.fullmatch(content) and not reopened
        marker = None if thematic else LIST_MARKER.match(content)
        while (marker and not (fence or raw is not None) and
               (not paragraph or sibling or list_interrupts(content, marker))):
            end, list_indent, base_column, extra_indent = list_padding(content, marker, base_column)
            quote_at, width = markers.pop(0) if markers else (depth, list_indent)
            if not quote_at:  # Reordering moves a quote's padding after an enclosing marker; use the source indent.
                list_indent = width
            lists.append((list_indent, quote_at))
            prefix += end
            content = ln[prefix:]
            paragraph = False
            thematic = THEMATIC.fullmatch(content)
            indent = indent_prefix(content, start=base_column)[1] + extra_indent
            marker = None if thematic or indent >= 4 else LIST_MARKER.match(content)
        indent = indent_prefix(content, start=base_column)[1] + extra_indent
        mark = LINK_FENCE.match(content)
        if fence:
            result.append(blank(ln))
            if mark and mark[1].startswith(fence) and not content[mark.end():].strip():
                fence = None
            paragraph = False
            continue
        if raw is not None:
            result.append(blank(ln))
            if (not raw and not content.strip()) or (raw and re.search(raw, content, re.I)):
                raw = None
            continue
        if indent >= 4 and not paragraph:
            result.append(blank(ln))
            continue
        mark = LINK_FENCE.match(content)
        html = re.match(r'^ {0,3}<(pre|script|style|textarea)(?:\s|>|$)', content, re.I)
        if mark and (mark[1][0] == '~' or '`' not in content[mark.end():]):
            fence = mark[1]
            owner = (depth, list_indent)
            result.append(blank(ln))
            paragraph = False
        elif html:
            raw = r'</' + html[1] + r'\s*>'
            owner = (depth, list_indent)
            if re.search(raw, content, re.I):
                raw = None
            result.append(blank(ln))
            paragraph = False
        elif re.match(r'^ {0,3}(?:<!--|<\?|<![A-Z]|<!\[CDATA\[)', content):
            raw = (r'-->' if content.lstrip().startswith('<!--') else r'\?>' if content.lstrip().startswith('<?')
                   else r'\]\]>' if content.lstrip().startswith('<![CDATA[') else '>')
            owner = (depth, list_indent)
            if re.search(raw, content):
                raw = None
            result.append(blank(ln))
            paragraph = False
        elif (BLOCK_HTML.match(content)
              or (not paragraph and HTML_TAG.fullmatch(content.strip()))):
            raw = ''  # Ordinary HTML blocks end at a blank line.
            owner = (depth, list_indent)
            result.append(blank(ln))
            paragraph = False
        else:
            if not paragraph and content.lstrip().startswith('['):
                definition = definition_candidate(lines, line_index, content, depth, list_indent)
                if definition:
                    label, dest, count = definition
                    definitions.append((label, line_index + 1, dest))
                    consumed = line_index + count
                    result.append(blank(ln))
                    continue
            result.append(' ' * prefix + content)
            boundary = (thematic or BLOCK_HEADING.match(content) or
                        (paragraph and lazy is None and re.fullmatch(r' {0,3}(?:=+|-+)[ \t]*', content)))
            if lazy is not None and paragraph and not boundary:
                lists = lazy
            if content.strip():
                eligible.append((line_index, not paragraph or bool(boundary), bool(boundary)))
            paragraph = bool(content.strip()) and not boundary
    return '\n'.join(result), definitions, block_regions(result, eligible)


def link_destinations(lines):
    """Resolve inline syntax once, in source order, inside eligible blocks."""
    text, collected, regions = markdown_text(lines)
    normalize = lambda value: re.sub(r'[ \t\r\n]+', ' ', value.strip(' \t\r\n')).casefold()
    definitions, used = {}, set()
    for label, line, dest in collected:
        definitions.setdefault(normalize(label), (line, dest))
    for begin, end, line in regions:
        # Index exact backtick-run closers without assigning token ownership yet.
        closers, latest = {}, {}
        runs = list(BACKTICKS.finditer(text, begin, end))
        for run in reversed(runs):
            size = run.end() - run.start()
            # An escaped first backtick may leave a shorter opening run.
            for width in range(1, size + 1):
                closers[run.end() - width] = latest.get(width)
            latest[size] = run.start()
        stack, generation, pos = [], 0, begin
        while pos < end:
            char, stop = text[pos], pos + 1
            if char == '\\' and pos + 1 < end and text[pos + 1] in PUNCTUATION:
                stop = pos + 2
            elif char == '`':
                run = BACKTICKS.match(text, pos, end)
                close = closers.get(pos)
                stop = close + run.end() - pos if close is not None else run.end()
            elif char == '<':
                token = AUTOLINK.match(text, pos, end) or INLINE_HTML.match(text, pos, end)
                if token:
                    stop = token.end()
            elif char == '[' or (char == '!' and text[pos + 1:pos + 2] == '['):
                image = char == '!'
                opening = pos + image
                stack.append((opening, line, image, generation))
                stop = opening + 1
            elif char == ']' and stack:
                opening, source_line, image, opened_generation = stack.pop()
                if image or opened_generation == generation:
                    target, reference = None, None
                    if stop < end and text[stop] == '(':
                        found = destination(text, stop + 1, end)
                        tail = INLINE_END.match(text, found[1], end) if found else None
                        if tail:
                            target, stop = found[0], tail.end()
                    if target is None:
                        label = reference_label(text, stop, end) if text[stop:stop + 1] == '[' else None
                        own = text[opening + 1:pos] if pos - opening <= 1000 else ''
                        value = (label[0] or own) if label else own
                        if valid_label(value):
                            key = normalize(value)
                            if key in definitions:
                                reference = key
                                if label:
                                    stop = label[1]
                    if target is not None or reference is not None:
                        if not image:
                            generation += 1  # Earlier link openers become inactive; images remain active.
                        if reference is not None:
                            used.add(reference)
                        else:
                            yield source_line, target
            line += text.count('\n', pos, stop)
            pos = stop
    for name, value in definitions.items():
        if name in used:
            yield value


def valid_label(value):
    if not value.strip(' \t\r\n') or len(value) > 999 or BLANK_LINE.search(value):
        return False
    pos = 0
    while pos < len(value):
        if value[pos] == '\\' and pos + 1 < len(value) and value[pos + 1] in PUNCTUATION:
            pos += 2
            continue
        if value[pos] in '[]':
            return False
        pos += 1
    return True


def reference_label(text, start, end):
    pos = start + 1
    while pos < end and pos - start <= 1000:
        if text[pos] == '\\' and pos + 1 < end and text[pos + 1] in PUNCTUATION:
            pos += 2
            continue
        if text[pos] == ']':
            value = text[start + 1:pos]
            return (value, pos + 1) if not value or valid_label(value) else None
        if text[pos] == '[':
            break
        pos += 1
    return None


def link_problems(cfg):
    """Check links in routed sources and wiki pages."""
    paths = {s['path'].replace('\\', '/') for t in cfg['topics'].values() for s in t['sources']}
    sources = {os.path.abspath(os.path.join(ROOT, p)) for p in paths}
    wiki = cfg.get('wikiDir', 'wiki')
    router = os.path.abspath(os.path.join(ROOT, cfg.get('routerFile', f'{wiki}/README.md')))
    paths.add(router)
    paths = {os.path.abspath(os.path.join(ROOT, p)) for p in paths}
    wiki_paths, bad = set(), []
    pending = [(os.path.join(ROOT, wiki), frozenset())]
    while pending:
        directory, ancestors = pending.pop()
        canonical = os.path.realpath(directory)
        if not (canonical == ROOT or canonical.startswith(os.path.join(ROOT, ''))):
            bad.append(f'{os.path.relpath(directory, ROOT).replace(os.sep, "/")}: wiki directory is outside repo')
            continue
        if canonical in ancestors:
            continue
        try:
            with os.scandir(directory) as entries:
                for entry in entries:
                    if entry.is_dir():
                        pending.append((entry.path, ancestors | {canonical}))
                    elif entry.name.endswith('.md'):
                        wiki_paths.add(os.path.abspath(entry.path))
        except OSError as error:
            bad.append(f'{os.path.relpath(directory, ROOT).replace(os.sep, "/")}: cannot scan wiki directory: {error}')
    for path in sorted(paths | wiki_paths):
        rel = os.path.relpath(path, ROOT).replace(os.sep, '/')
        canonical = os.path.realpath(path)
        if not canonical.startswith(os.path.join(ROOT, '')) or not os.path.isfile(path):
            if path == router:
                bad.append(f'{rel}: router is not a file inside repo')
            elif path in wiki_paths and path not in sources:
                bad.append(f'{rel}: wiki page is not a file inside repo')
            continue  # Rendering retains ownership of invalid configured sources.
        try:
            with open(path, encoding='utf-8') as source:
                lines = source.read().split('\n')
        except (ValueError, OSError) as error:
            bad.append(f'{rel}: {error}')
            continue
        for line, raw in link_destinations(lines):
            dest = markdown_unescape(raw)
            if re.match(r'^[A-Za-z][A-Za-z0-9+.-]*:', dest) or dest.startswith(('/', '\\', '#', '?')):
                continue
            dest = unquote(re.split(r'[?#]', dest, maxsplit=1)[0])
            if not dest:
                continue
            try:
                target = os.path.realpath(os.path.normpath(os.path.join(os.path.dirname(path), dest)))
            except (OSError, ValueError):
                target = ''
            if not target.startswith(os.path.join(ROOT, '')) or not os.path.isfile(target):
                bad.append(f'{rel}:{line}: relative link {raw!r} is not a file inside repo')
    return bad


if __name__ == '__main__':
    with open(CFG_PATH, encoding='utf-8') as config:
        problems = link_problems(json.load(config))
    for problem in problems:
        print(f'FAIL {problem}', file=sys.stderr)
    sys.exit(1 if problems else 0)
