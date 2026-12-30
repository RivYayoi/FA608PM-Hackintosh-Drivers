#!/usr/bin/env python3
"""Build a private FA608PM USB directory. No disk, NVRAM or firmware access."""
import argparse
import hashlib
import http.client
import io
import json
from pathlib import Path, PurePosixPath
import plistlib
import re
import tempfile
import time
import urllib.parse
import urllib.request
import uuid
import zipfile

HERE = Path(__file__).resolve().parent
TEMPLATE = HERE.parent / 'EFI'
CONFIG = 'OC/config.plist'
KEYS = ('SystemSerialNumber', 'MLB', 'SystemUUID', 'ROM')
GUID = '7C436110-AB2A-4BBB-A880-FE41995C9F82'
MODES = {'auto': '', 'external': '-nmgopfboff', 'hybrid': 'nmhybrid=1',
         'bt-recovery': '-nmgopfboff -rtbtcompatoff'}


class CheckError(ValueError):
    pass


def require(ok, message):
    if not ok:
        raise CheckError(message)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def safe(root, rel):
    p = PurePosixPath(rel)
    require(not p.is_absolute() and '..' not in p.parts and ':' not in rel
            and '\\' not in rel and rel == p.as_posix(), 'Invalid relative path')
    target = root / rel
    require(root.resolve() in target.resolve().parents, 'Path escapes root')
    return target


def read_plist(path):
    data = path.read_bytes()
    try:
        return plistlib.loads(data)
    except Exception:
        # XML and binary plist parsers can include private field values in errors.
        raise CheckError('Invalid plist. Check the XML or binary plist format.') from None


def load_identity(cfg):
    try:
        g = cfg['PlatformInfo']['Generic']
    except (KeyError, TypeError):
        raise CheckError('Missing PlatformInfo / Generic in the supplied plist') from None
    require(isinstance(g, dict), 'PlatformInfo / Generic must be a dictionary')
    for key in ('SystemProductName',) + KEYS:
        require(key in g, 'Missing PlatformInfo / Generic / ' + key)
    require(g['SystemProductName'] == 'MacBookPro16,2', 'Expected MacBookPro16,2')
    for k, size in [('SystemSerialNumber', 12), ('MLB', 17)]:
        text = g[k]
        require(isinstance(text, str) and len(text) == size and len(set(text)) > 2
                and re.fullmatch('[A-Z0-9]+', text), 'Fill in your own ' + k)
    value = g['SystemUUID']
    require(isinstance(value, str) and re.fullmatch(
        r'[0-9a-fA-F]{8}(?:-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}', value),
        'SystemUUID must use the 8-4-4-4-12 hexadecimal format')
    require(0 < uuid.UUID(value).int < 2**128-1,
            'Fill in a valid SystemUUID')
    rom = g['ROM']
    require(type(rom) is bytes and len(rom) == 6 and any(rom) and rom != b'\xff'*6,
            'ROM must be 6 non-placeholder bytes of type Data')
    return {key: g[key] for key in KEYS}


def original():
    cfg = read_plist(TEMPLATE / CONFIG)
    require(not cfg['Misc']['Entries'] and not any(
        cfg['PlatformInfo']['Generic'][key] for key in KEYS[:3])
        and cfg['PlatformInfo']['Generic']['ROM'] == bytes(6),
        'Start with the untouched public EFI template')
    return cfg


def configure(cfg, mode, identity=None):
    if identity:
        cfg['PlatformInfo']['Generic'].update(identity)
    if MODES[mode]:
        nv = cfg['NVRAM']['Add'][GUID]
        nv['boot-args'] += ' ' + MODES[mode]
    return cfg


def inspect(root, lock, need_identity):
    for name, h in lock['files'].items():
        if name != CONFIG:
            require(sha(safe(root, name).read_bytes()) == h, 'Mismatch: ' + name)
    cfg = read_plist(root / CONFIG)
    ident = load_identity(cfg) if need_identity else None
    found = [m for m in MODES if configure(original(), m, ident) == cfg]
    require(len(found) == 1, 'Unexpected config edits. Compare your private copy with the template.')
    ids = set()
    for x in cfg['Kernel']['Add']:
        if not x['Enabled']:
            continue
        bundle = safe(root / 'OC/Kexts', x['BundlePath'])
        info = read_plist(safe(bundle, x['PlistPath']))
        key = info['CFBundleIdentifier']
        require(key not in ids, 'Duplicate kext: ' + key)
        ids.add(key)
        if x['ExecutablePath']:
            binary = safe(bundle, x['ExecutablePath'])
            require(binary.is_file() and binary.name == info['CFBundleExecutable'],
                    'Missing kext executable')
    for items, directory in [(cfg['UEFI']['Drivers'], 'Drivers'),
                             (cfg['ACPI']['Add'], 'ACPI'), (cfg['Misc']['Tools'], 'Tools')]:
        for x in items:
            if x['Enabled']:
                require(safe(root/'OC'/directory, x['Path']).is_file(), 'Missing ' + x['Path'])
    print('Verified', len(lock['files']), 'files and', len(ids), 'enabled kext entries. Mode:', found[0])


def get_archive(entry, cache, offline):
    if cache:
        p = safe(cache, entry['name'])
        if p.is_file():
            data = p.read_bytes()
            require(sha(data) == entry['sha256'],
                    'Cached archive SHA-256 mismatch: ' + entry['name'] +
                    '. Replace it with the exact archive from sources.json or retry online without --cache.')
            return data
    require(not offline, 'Offline archive missing: ' + entry['name'])
    url = entry['url']
    u = urllib.parse.urlsplit(url)
    require(u.scheme == 'https' and u.hostname in
            ('github.com', 'raw.githubusercontent.com', 'codeload.github.com'), 'Unexpected source')
    for attempt in range(3):
        try:
            print('Downloading', entry['name'], flush=True)
            request = urllib.request.Request(url, headers={'User-Agent': 'FA608PM-USB-Builder/1'})
            with urllib.request.urlopen(request, timeout=60) as res:
                require(res.geturl().startswith('https://'), 'HTTPS required')
                data = res.read(40 * 1024 * 1024)
            require(len(data) < 40 * 1024 * 1024, 'Archive too large')
            # A short response can end without raising IncompleteRead.
            if sha(data) == entry['sha256']:
                return data
            if attempt == 2:
                raise CheckError('Downloaded archive SHA-256 mismatch: ' + entry['name'])
        except (OSError, http.client.HTTPException):
            if attempt == 2:
                raise CheckError('Download failed. See sources.json for ' + entry['name']) from None
        time.sleep(2 + attempt)


def adjust(name, data):
    # Only the address filter of this precise build is different from upstream.
    if name == 'OC/Kexts/VoodooI2CHID.kext/Contents/Info.plist':
        tag = b'<string>PNP0C50</string>'
        require(data.count(tag) == 1, 'Unexpected VoodooI2CHID metadata')
        data = data.replace(tag, tag + b'\n\t\t\t\t<key>i2cAddress</key>\n\t\t\t\t<integer>21</integer>')
    return data


def assemble(args, lock):
    out = args.out.resolve()
    require(not out.exists() and out.parent.is_dir(), 'Choose a new output directory in an existing folder')
    require(out != HERE.parent and HERE.parent not in out.parents, 'Keep private output outside the repository')
    files = {}
    for name, h in lock['files'].items():
        p = safe(TEMPLATE, name)
        if p.is_file():
            data = p.read_bytes()
            require(sha(data) == h, 'Changed template: ' + name)
            files[name] = data
    if args.donor:
        # Read only explicitly listed dependencies. Never read the donor config or logs.
        for name in lock['files'].keys() - files.keys():
            require(name != CONFIG, 'Missing public template')
            src = safe(args.donor, name)
            if src.is_file():
                blob = src.read_bytes()
                if sha(blob) == lock['files'][name]:
                    files[name] = blob
    for entry in lock['archives']:
        missing = sorted(entry['members'].keys() - files.keys())
        if not missing:
            continue
        data = get_archive(entry, args.cache, args.offline)
        with zipfile.ZipFile(io.BytesIO(data)) as z:
            for name in missing:
                member = entry['members'][name]
                require(z.getinfo(member).file_size < 20*1024*1024, 'Unexpected file size')
                blob = adjust(name, z.read(member))
                require(sha(blob) == lock['files'][name], 'File SHA-256 mismatch: ' + name)
                files[name] = blob
    require(files.keys() == lock['files'].keys(), 'Incomplete dependency list')
    # Read identity locally only after the last network request. Never print values.
    ident = load_identity(read_plist(args.identity)) if args.identity else None
    files[CONFIG] = plistlib.dumps(configure(original(), args.mode, ident), sort_keys=False)
    with tempfile.TemporaryDirectory(prefix='.fa608pm-', dir=out.parent) as tmp:
        stage = Path(tmp) / 'package'
        dest = stage / 'EFI'
        for name, data in files.items():
            target = safe(dest, name)
            target.parent.mkdir(exist_ok=True, parents=True)
            with target.open('xb') as f:
                f.write(data)
            if '/MacOS/' in name or name.lower().endswith('.efi'):
                target.chmod(0o755)
        inspect(dest, lock, bool(ident))
        require(not out.exists(), 'Destination already exists')
        stage.rename(out)
    if not ident:
        print('NOT READY TO BOOT. Fill in all four identity fields in the output copy.')
    print('Run --check on the output directory, then use ocvalidate 1.0.9.')


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--mode', choices=list(MODES), default='auto')
    p.add_argument('--out', type=Path, default=HERE.parent.parent / 'FA608PM-USB')
    p.add_argument('--identity', type=Path, help='Read only four fields from your own MacBookPro16,2 plist')
    p.add_argument('--donor', type=Path, help='Your EFI folder containing OC, for missing files only')
    p.add_argument('--cache', type=Path, help='Folder containing archives named as in sources.json')
    p.add_argument('--offline', action='store_true', help='Never download anything')
    p.add_argument('--check', type=Path, help='Verify a prepared directory offline, including identity formats')
    a = p.parse_args()
    try:
        lock = json.loads((HERE / 'sources.json').read_text(encoding='utf-8'))
        require(sha((TEMPLATE/CONFIG).read_bytes()) == lock['files'][CONFIG], 'Changed public template')
        if a.check:
            inspect(a.check / 'EFI', lock, True)
        else:
            assemble(a, lock)
    except (OSError, ValueError, KeyError, TypeError, zipfile.BadZipFile, plistlib.InvalidFileException) as exc:
        if isinstance(exc, CheckError):
            p.error(str(exc))
        p.error('Check file access, the supplied plist and source archives (' + type(exc).__name__ + ')')


if __name__ == '__main__':
    main()
