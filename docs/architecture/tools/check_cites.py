#!/usr/bin/env python3
"""Verify every `path:line` cite AND every bare `:line` shorthand in the artifacts.

Bare shorthand resolves against the nearest preceding file path on the same line
(path may itself be written without a line spec). Unresolvable shorthand is
reported as BARE for manual review instead of being silently skipped.
"""
import os, re, sys

# 锚定脚本自身位置（仓库根 = tools/../..），不再依赖调用方的 cwd。
ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), '..', '..', '..'))

# 严格模式：problems > 0 时非零退出，供 Taskfile/CI 当门禁使用；默认仍只打印，
# 便于人工核对历史账目（risk-review.md 的历史引用按「只追加不改写」保留）。
STRICT = '--strict' in sys.argv[1:]
FILES = [
    'docs/architecture/current-architecture.md',
    'docs/architecture/flows.md',
    'docs/architecture/risk-review.md',
    'docs/architecture/module-deps.dot',
    'docs/architecture/flows.dot',
    'docs/architecture/bald-c4.dsl',
    'docs/architecture/README.md',
    # R-9 补全：此前这六份含 path:line 引用的制品不在 FILES，把失效引用挪进来
    # 即可绕过 CI。全部纳入检查，历史账目统一进 STRICT_EXEMPT（见下）。
    'docs/architecture/architecture-debt-remediation.md',
    'docs/architecture/architecture-review-20261128.md',
    'docs/architecture/architecture-review-20261130.md',
    'docs/architecture/architecture-review-20261130-remediation.md',
    'docs/architecture/developer-experience-review.md',
    'docs/architecture/onexai-gap-review.md',
    'docs/architecture/open-items.md',
    'docs/architecture/race-coverage.md',
]
EXT = r'(?:go|proto|yml|yaml|json|mod|md|dot|dsl|sum)'
# a file path; optionally followed by :line spec
# the lookbehind also rejects '*' so shell globs ('*_test.go' in commands) never count as citations
PATH = re.compile(r'(?<![A-Za-z0-9_./-])(?<!\*)([A-Za-z0-9_.][A-Za-z0-9_./-]*\.' + EXT + r')((?::\d+(?:-\d+)?)(?:,\d+(?:-\d+)?)*)?(?![.\w-])')
BARE = re.compile(r'(?<![A-Za-z0-9_./-]):(\d+)(?:-(\d+))?')

all_files = []
for dp, dn, fn in os.walk(ROOT):
    # dp 在 Windows 是反斜杠路径，先归一化再判 .git，否则两平台扫描集不同。
    if '/.git' in dp.replace(os.sep, '/'):
        continue
    for f in fn:
        # os.path.relpath 在 Windows 返回反斜杠；统一成 POSIX 分隔符，否则
        # 下面的 p.split('/') 后缀索引会把每条路径当成单段，resolve 全部 NOFILE。
        all_files.append(os.path.relpath(os.path.join(dp, f), ROOT).replace(os.sep, '/'))
by_suffix = {}
for p in all_files:
    parts = p.split('/')
    for i in range(len(parts)):
        by_suffix.setdefault('/'.join(parts[i:]), []).append(p)


def resolve(path):
    if path.startswith('./'):
        path = path[2:]
    if os.path.isfile(os.path.join(ROOT, path)):
        return path, None
    c = sorted(set(by_suffix.get(path, [])))
    if len(c) == 1:
        return c[0], None
    if len(c) > 1:
        return None, 'AMBIGUOUS(%d): %s' % (len(c), ', '.join(c[:3]))
    return None, 'NOFILE'


_cache = {}
def lines_of(rel):
    if rel not in _cache:
        with open(os.path.join(ROOT, rel), encoding='utf-8', errors='replace') as fh:
            _cache[rel] = fh.read().splitlines()
    return _cache[rel]


# 历史账目豁免：这些文档按「只追加不改写」保留当时的引用快照（评审/排期/
# 诊断登记当时的事实），其中的悬空引用属历史记录，不是新增制品的失效引用。
# --strict 只拦其余制品的 problems；豁免清单与逐条豁免数显式打印，绝不静默放行。
# 现役制品（current-architecture.md / flows.md / *.dot / *.dsl / README.md /
# open-items.md / race-coverage.md）不在此列，其失效引用一律判红。
STRICT_EXEMPT = {
    'docs/architecture/risk-review.md',
    'docs/architecture/architecture-debt-remediation.md',
    'docs/architecture/architecture-review-20261128.md',
    'docs/architecture/architecture-review-20261130.md',
    'docs/architecture/architecture-review-20261130-remediation.md',
    'docs/architecture/developer-experience-review.md',
    'docs/architecture/onexai-gap-review.md',
}

checked, problems, bare_ok, bare_bad = set(), 0, 0, 0
blocking_problems, exempt_problems = 0, 0
for doc in FILES:
    # 文档路径同样锚定 ROOT——否则从任意 cwd 调用会全部 MISSING DOC，
    # 「跨平台/跨 cwd 结果一致」就只是一句注释。
    doc_path = os.path.join(ROOT, doc)
    if not os.path.exists(doc_path):
        # 门禁文件被删/改名必须判红，否则「全部文档都没了」反而得到 0 problems 的假绿。
        print('MISSING DOC', doc)
        problems += 1
        blocking_problems += 1
        continue
    print('\n### ' + doc)
    with open(doc_path, encoding='utf-8', errors='replace') as fh:
        raw = fh.read().replace('\\n', ' ')
    current = None
    for lineno, line in enumerate(raw.splitlines(), 1):
        cont = bool(re.match(r'^(\s|[-*] |\d+\. )', line))
        if not cont:
            current = None
        tokens = []
        for m in PATH.finditer(line):
            if '*' in m.group(1) or '{' in m.group(1):
                continue  # glob pattern, not a citation
            tokens.append((m.start(), m.group(1), m.group(2)))
        for m in BARE.finditer(line):
            if not m.group(2):  # 'N-M' shorthand handled by BARE range only via PATH; treat single
                pass
            tokens.append((m.start(), None, ':' + m.group(1) + (('-' + m.group(2)) if m.group(2) else '')))
        tokens.sort()
        for pos, path, spec in tokens:
            if path:
                current = path
                rel, err = resolve(path)
                if err:
                    print('  !! L%d %-28s %s %s' % (lineno, path, spec or '', err)); problems += 1
                    if doc in STRICT_EXEMPT:
                        exempt_problems += 1
                    else:
                        blocking_problems += 1
                    current = None
                    continue
            else:
                rel = None
                if current:
                    rel, err = resolve(current)
                    if err:
                        rel = None
            if not spec:
                continue
            for one in spec.split(','):
                body = one.lstrip(':')
                nums = [int(x) for x in body.split('-') if x]
                for n in nums:
                    if n == 0:
                        continue  # ':0' is the dynamic-port token, not a line
                    if rel is None:
                        if path is None and ('端口' not in line[max(0, pos - 8):pos]):
                            print('  ?? L%d BARE %-10s (no preceding file)' % (lineno, one)); bare_bad += 1
                        continue
                    key = (rel, n)
                    if key in checked:
                        continue
                    checked.add(key)
                    ls = lines_of(rel)
                    if n > len(ls):
                        print('  !! L%d OOR %s%s (file has %d lines)' % (lineno, rel, one, len(ls)))
                        problems += 1
                        if doc in STRICT_EXEMPT:
                            exempt_problems += 1
                        else:
                            blocking_problems += 1
                        continue
                    content = ls[n - 1].strip()
                    if path is None:
                        bare_ok += 1
                    mark = '    ' if content else ' ~  '
                    print('  %sL%-4d %-42s :%-5d | %s' % (mark, lineno, rel, n, content[:90]))

print('\nchecked cites: %d, problems: %d, bare-resolved: %d, bare-unresolved: %d'
      % (len(checked), problems, bare_ok, bare_bad))
if STRICT:
    print('strict blocking problems: %d; historical exempt: %d (exempt files: %s)'
          % (blocking_problems, exempt_problems, ', '.join(sorted(STRICT_EXEMPT))))

if STRICT and blocking_problems > 0:
    sys.exit(1)
sys.exit(0)
