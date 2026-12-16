#!/usr/bin/env python3
"""Stage modules from the complete release plan in an isolated Go proxy.

Usage: python3 scripts/release-candidate.py -- sh scripts/verify-published.sh
Only planned, untagged versions are staged; verify real proxies after publishing.
"""
import argparse
import json
import os
from pathlib import Path
import stat
import shutil
import subprocess
import tempfile
import zipfile


def run(args, cwd, env):
    return subprocess.check_output(args, cwd=cwd, env=env, text=True).strip()


def escape(value):
    return ''.join('!' + c.lower() if c.isupper() else c for c in value)


def remove_candidate(path):
    if path.is_dir():
        for directory, subdirectories, _ in os.walk(path):
            os.chmod(directory, stat.S_IWRITE | stat.S_IREAD | stat.S_IEXEC)
            for subdirectory in subdirectories:
                os.chmod(Path(directory) / subdirectory, stat.S_IWRITE | stat.S_IREAD | stat.S_IEXEC)
        shutil.rmtree(path)
    else:
        path.unlink(missing_ok=True)


def stage(source, change, proxy, timestamp):
    module, version = change['module'], change['next']
    directory = source / change['dir']
    nested = [p.parent for p in directory.rglob('go.mod') if p.parent != directory]
    target = proxy / escape(module) / '@v'
    target.mkdir(parents=True)
    escaped_version = escape(version)
    prefix = module + '@' + version + '/'
    with zipfile.ZipFile(target / (escaped_version + '.zip'), 'w', zipfile.ZIP_DEFLATED) as archive:
        for path in sorted(directory.rglob('*')):
            if path.is_file() and not path.is_symlink() and 'vendor' not in path.relative_to(directory).parts and not any(parent in path.parents for parent in nested):
                archive.write(path, prefix + path.relative_to(directory).as_posix())
        if directory != source and not (directory / 'LICENSE').exists() and (source / 'LICENSE').exists():
            archive.write(source / 'LICENSE', prefix + 'LICENSE')
    (target / (escaped_version + '.mod')).write_bytes((directory / 'go.mod').read_bytes())
    (target / (escaped_version + '.info')).write_text(json.dumps({'Version': version, 'Time': timestamp}) + '\n')
    (target / 'list').write_text(version + '\n')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('command', nargs=argparse.REMAINDER)
    args = parser.parse_args()
    command = args.command[1:] if args.command[:1] == ['--'] else args.command
    if not command:
        parser.error('provide a preflight command after --')
    root = Path(__file__).resolve().parent.parent
    env = dict(os.environ, GOWORK='off')
    head = run(['git', 'rev-parse', 'HEAD'], root, env)
    if run(['git', 'status', '--porcelain', '--untracked-files=normal'], root, env):
        parser.error('commit changes before candidate packaging; plan and zip must share HEAD')
    with tempfile.TemporaryDirectory(prefix='bald-release-candidate-') as temporary:
        work = Path(temporary)
        plan_path = work / 'plan.json'
        subprocess.run(['go', 'run', './cmd/bald', 'release', 'plan', '--out', str(plan_path)], cwd=root / 'cli', env=env, check=True)
        plan = json.loads(plan_path.read_text())
        if plan['head'] != head:
            raise ValueError('release plan HEAD changed during packaging')
        changes = plan['changes']
        if not changes:
            return subprocess.run(command, cwd=root, env=env).returncode
        archive_path = work / 'source.tar'
        with archive_path.open('wb') as output:
            subprocess.run(['git', 'archive', head], cwd=root, stdout=output, check=True)
        source = work / 'source'
        source.mkdir()
        subprocess.run(['tar', '-xf', str(archive_path), '-C', str(source)], check=True)
        timestamp = run(['git', 'show', '-s', '--format=%cI', head], root, env)
        proxy = work / 'proxy'
        for change in changes:
            check = subprocess.run(['git', 'show-ref', '--verify', '--quiet', 'refs/tags/' + change['tag']], cwd=root)
            if check.returncode != 1:
                raise ValueError('planned tag exists or cannot be checked: ' + change['tag'])
            stage(source, change, proxy, timestamp)
            print('== staged candidate ' + change['module'] + '@' + change['next'] + ' source=' + head, flush=True)
        module_cache = Path(run(['go', 'env', 'GOMODCACHE'], root, env))
        public_proxy = run(['go', 'env', 'GOPROXY'], root, env)
        proxies = [proxy.as_uri(), (module_cache / 'cache/download').as_uri()]
        if public_proxy != 'off':
            proxies.append(public_proxy)
        no_sum = [env.get('GONOSUMDB', run(['go', 'env', 'GONOSUMDB'], root, env))]
        no_sum.extend(change['module'] for change in changes)
        candidate_paths = []
        for change in changes:
            module = escape(change['module'])
            version = escape(change['next'])
            module_dir = module_cache / (module + '@' + version)
            download_dir = module_cache / 'cache' / 'download' / module / '@v'
            paths = [module_dir] + [download_dir / (version + suffix) for suffix in ('.info', '.mod', '.zip', '.ziphash', '.lock')]
            if any(path.exists() for path in paths):
                raise ValueError('candidate release version is already cached: ' + change['module'] + '@' + change['next'])
            candidate_paths.extend(paths)
        env.update(GOMODCACHE=str(module_cache), GOPROXY=','.join(proxies), GONOSUMDB=','.join(x for x in no_sum if x))
        if 'BALD_LIB_VERSION' in env:
            env.pop('BALD_LIB_VERSION')
            root_change = next((change for change in changes if change['module'] == 'github.com/kalandramo/bald'), None)
            if root_change is not None:
                env['BALD_LIB_VERSION'] = root_change['next']
        print('== candidate artifacts are temporary; verify real proxies after tags publish', flush=True)
        try:
            return subprocess.run(command, cwd=root, env=env).returncode
        finally:
            for path in reversed(candidate_paths):
                remove_candidate(path)


if __name__ == '__main__':
    raise SystemExit(main())
