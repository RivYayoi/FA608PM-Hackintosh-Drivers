"""Make the public ZIP from the pinned blank template and release binaries."""
from pathlib import Path
import argparse
import hashlib
import json
import subprocess
import zipfile

HERE = Path(__file__).resolve().parent
LOCK = 'cc634788cd121c52659722f0af4f40e78400264386e5d32c5858c78f98b81c6b'
OC = '68ac1c968de5122a815cd6f320c7fa6e85cf18002bf7a5499c2d2b0a9bd562ac'


def digest(data):
    return hashlib.sha256(data).hexdigest()


def pinned(path, expected):
    data = path.read_bytes()
    if digest(data) != expected:
        raise ValueError('Unexpected input: ' + path.name)
    return data


def build(args):
    root = HERE.parent
    raw = pinned(root / 'sources.json', LOCK)
    lock = json.loads(raw)
    files = {'Kit/sources.json': raw}
    for name in ['Windows-一键生成.cmd', 'macOS-一键生成.command', '先读我.txt']:
        files[name] = (HERE / name).read_bytes()
    skipped = {name for a in lock['archives'] for name in a['members']}
    for name, sha in lock['files'].items():
        if name not in skipped:
            files['Kit/EFI/' + name] = pinned(root.parent / 'EFI' / name, sha)
    for name in ['FA608PM.exe', 'FA608PM-macOS']:
        files['Kit/' + name] = (args.bin / name).read_bytes()
    pinned(args.oc, OC)
    with zipfile.ZipFile(args.oc) as archive:
        for tool in ['macserial', 'ocvalidate']:
            for suffix in ['', '.exe']:
                name = tool + suffix
                files['Kit/' + name] = archive.read('Utilities/' + tool + '/' + name)
            files['Kit/Licenses/' + tool + '.md'] = archive.read('Utilities/' + tool + '/README.md')
    # Include only tracked license notices, never an untracked cache or output.
    listed = subprocess.check_output(['git', 'ls-files', '-z', '--', 'Licenses'], cwd=root)
    for name in listed.decode('utf-8').split('\0'):
        if name:
            files['Kit/' + name] = (root / name).read_bytes()
    for name in ['LICENSE', 'PATENTS']:
        files['Kit/Licenses/Go-' + name + '.txt'] = (args.goroot / name).read_bytes()
    files['Kit/ORIGINS.md'] = (root / 'ORIGINS.md').read_bytes()
    files['SHA256SUMS.txt'] = ''.join(
        digest(data) + '  ' + name + '\n' for name, data in sorted(files.items())
    ).encode()
    executables = {'macOS-一键生成.command', 'Kit/FA608PM-macOS', 'Kit/macserial', 'Kit/ocvalidate'}
    with zipfile.ZipFile(args.out, 'w', zipfile.ZIP_DEFLATED, compresslevel=9) as archive:
        for name, data in sorted(files.items()):
            entry = zipfile.ZipInfo('FA608PM-OneClick/' + name, (2026, 12, 30, 0, 0, 0))
            entry.create_system = 3
            executable = name in executables or '/MacOS/' in name or name.endswith('.efi')
            entry.external_attr = (0o100755 if executable else 0o100644) << 16
            archive.writestr(entry, data, compress_type=zipfile.ZIP_DEFLATED, compresslevel=9)
    print(digest(args.out.read_bytes()), args.out.name)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    for key in ['bin', 'oc', 'goroot', 'out']:
        parser.add_argument('--' + key, required=True, type=Path)
    build(parser.parse_args())
