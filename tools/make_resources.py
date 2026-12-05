"""Builds rsrc_windows_amd64.syso: the Windows resources linked into Lumen.exe
(app icon, version/publisher details shown in File Properties, and an
application manifest). Go links any *_windows_amd64.syso automatically.

Run after changing the icon or details:  python3 tools/make_resources.py
Needs only the Python standard library (and assets/icon-*.png from make_icon.py).
"""
import os, re, struct, datetime

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.join(HERE, '..')
YEAR = datetime.date.today().year

version = re.search(r'const version = "([\d.]+)"', open(os.path.join(ROOT, 'main.go')).read()).group(1)
v = [int(x) for x in (version.split('.') + ['0'] * 4)[:4]]

AUTHOR = 'Wesley Collins'
STRINGS = [
    ('CompanyName', AUTHOR),
    ('FileDescription', 'Lumen Game Launcher'),
    ('FileVersion', '.'.join(map(str, v))),
    ('InternalName', 'Lumen'),
    ('LegalCopyright', f'Copyright © {YEAR} {AUTHOR}. Released under the MIT License.'),
    ('OriginalFilename', 'Lumen.exe'),
    ('ProductName', 'Lumen'),
    ('ProductVersion', version),
    ('Comments', f'Lumen is a lightweight, console-style game launcher for Windows with controller support, '
                 f'capture, media players, background music and performance tools. Designed and developed by {AUTHOR}.'),
    ('Author', AUTHOR),
]

MANIFEST = f'''<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <assemblyIdentity type="win32" name="WesleyCollins.Lumen" version="{'.'.join(map(str, v))}" processorArchitecture="amd64"/>
  <description>Lumen Game Launcher by {AUTHOR}</description>
  <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3">
    <security><requestedPrivileges><requestedExecutionLevel level="asInvoker" uiAccess="false"/></requestedPrivileges></security>
  </trustInfo>
  <compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1">
    <application><supportedOS Id="{{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}}"/></application>
  </compatibility>
</assembly>
'''.encode('utf-8')

RT_ICON, RT_GROUP_ICON, RT_VERSION, RT_MANIFEST = 3, 14, 16, 24
LANG = 0x0409

def pad4(b): return b + b'\0' * (-len(b) % 4)

def vs_node(key, value=b'', wtype=1, value_len=None, children=()):
    k = (key + '\0').encode('utf-16-le')
    body = pad4(struct.pack('<HHH', 0, 0, 0) + k) + value
    for c in children:
        body = pad4(body) + c
    if value_len is None:
        value_len = len(value) // 2 if wtype == 1 else len(value)
    return struct.pack('<HHH', len(body), value_len, wtype) + body[6:]

def version_info():
    fixed = struct.pack('<13I', 0xFEEF04BD, 0x00010000, (v[0] << 16) | v[1], (v[2] << 16) | v[3], (v[0] << 16) | v[1], (v[2] << 16) | v[3],
                        0x3F, 0, 0x40004, 1, 0, 0, 0)
    strings = [vs_node(k, (val + '\0').encode('utf-16-le'), 1) for k, val in STRINGS]
    table = vs_node('040904B0', b'', 1, 0, strings)
    sfi = vs_node('StringFileInfo', b'', 1, 0, [table])
    var = vs_node('Translation', struct.pack('<HH', LANG, 1200), 0, 4)
    vfi = vs_node('VarFileInfo', b'', 1, 0, [var])
    return vs_node('VS_VERSION_INFO', fixed, 0, len(fixed), [sfi, vfi])

def icons():
    sizes = [256, 128, 96, 64, 48, 40, 32, 24, 20, 16]
    datas = [open(os.path.join(ROOT, 'assets', f'icon-{s}.png'), 'rb').read() for s in sizes]
    group = struct.pack('<HHH', 0, 1, len(sizes))
    for i, (s, d) in enumerate(zip(sizes, datas)):
        group += struct.pack('<BBBBHHIH', s % 256, s % 256, 0, 0, 1, 32, len(d), i + 1)
    return [(i + 1, d) for i, d in enumerate(datas)], group

def build():
    icon_list, group = icons()
    res = {RT_ICON: icon_list, RT_GROUP_ICON: [(1, group)], RT_VERSION: [(1, version_info())], RT_MANIFEST: [(1, MANIFEST)]}
    types = sorted(res)
    # Layout: root dir, one dir per type, one dir per name, data entries, data.
    def dir_size(n): return 16 + 8 * n
    off = dir_size(len(types))
    type_off, name_off = {}, {}
    for t in types:
        type_off[t] = off; off += dir_size(len(res[t]))
    for t in types:
        for nid, _ in res[t]:
            name_off[(t, nid)] = off; off += dir_size(1)
    entry_off = {}
    for t in types:
        for nid, _ in res[t]:
            entry_off[(t, nid)] = off; off += 16
    data_off = {}
    for t in types:
        for nid, d in res[t]:
            off += -off % 8
            data_off[(t, nid)] = off; off += len(d)
    buf = bytearray(off)
    def put_dir(at, entries):
        struct.pack_into('<IIHHHH', buf, at, 0, 0, 0, 0, 0, len(entries))
        for i, (ident, target) in enumerate(entries):
            struct.pack_into('<II', buf, at + 16 + 8 * i, ident, target)
    put_dir(0, [(t, 0x80000000 | type_off[t]) for t in types])
    relocs = []
    for t in types:
        put_dir(type_off[t], [(nid, 0x80000000 | name_off[(t, nid)]) for nid, _ in res[t]])
        for nid, d in res[t]:
            put_dir(name_off[(t, nid)], [(LANG, entry_off[(t, nid)])])
            struct.pack_into('<IIII', buf, entry_off[(t, nid)], data_off[(t, nid)], len(d), 0, 0)
            relocs.append(entry_off[(t, nid)])  # OffsetToData becomes an RVA when linked
            buf[data_off[(t, nid)]:data_off[(t, nid)] + len(d)] = d
    raw = bytes(buf)
    # COFF object: header, one .rsrc section, raw data, relocations, one symbol, empty string table.
    hdr_size, sec_size = 20, 40
    raw_ptr = hdr_size + sec_size
    rel_ptr = raw_ptr + len(raw)
    sym_ptr = rel_ptr + 10 * len(relocs)
    out = struct.pack('<HHIIIHH', 0x8664, 1, 0, sym_ptr, 1, 0, 0)
    out += struct.pack('<8sIIIIIIHHI', b'.rsrc', 0, 0, len(raw), raw_ptr, rel_ptr, 0, len(relocs), 0, 0x40000040)
    out += raw
    for r in relocs:
        out += struct.pack('<IIH', r, 0, 3)  # IMAGE_REL_AMD64_ADDR32NB against the section symbol
    out += struct.pack('<8sIhHBB', b'.rsrc', 0, 1, 0, 3, 0)
    out += struct.pack('<I', 4)
    path = os.path.join(ROOT, 'rsrc_windows_amd64.syso')
    open(path, 'wb').write(out)
    print(f'wrote {path} ({len(out)} bytes), version {version}')

if __name__ == '__main__':
    build()
