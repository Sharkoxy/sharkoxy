// Command mksyso writes a Windows resource object (.syso) with the app icon, a version block and a
// manifest. The Go linker picks it up for GOOS=windows builds, so the exe shows the Sharkoxy icon and
// publisher details in Explorer and runs without a UAC prompt. The icon group has ID 3, the ID Wails
// loads for its window icon.
//
//	go run ./tools/mksyso out.syso app.ico "File description" VERSION [--setup]
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode/utf16"
)

var le = binary.LittleEndian

func pad4(b []byte) []byte { return append(b, make([]byte, (4-len(b)%4)%4)...) }

func u16z(s string) []byte {
	var b bytes.Buffer
	for _, r := range utf16.Encode([]rune(s)) {
		binary.Write(&b, le, r)
	}
	return append(b.Bytes(), 0, 0)
}

func pack(v ...any) []byte {
	var b bytes.Buffer
	for _, x := range v {
		binary.Write(&b, le, x)
	}
	return b.Bytes()
}

// vsNode is one VS_VERSIONINFO-style node. wvl < 0 means "derive from value".
func vsNode(key string, value []byte, text bool, children []byte, wvl int) []byte {
	if wvl < 0 {
		wvl = len(value)
		if text {
			wvl = len(value) / 2
		}
	}
	typ := uint16(0)
	if text {
		typ = 1
	}
	body := pad4(append(pack(uint16(0), uint16(wvl), typ), u16z(key)...))
	if len(value) > 0 {
		body = append(body, pad4(value)...)
	}
	body = append(body, children...)
	le.PutUint16(body, uint16(len(body)))
	return body
}

func versionInfo(desc, ver, company, product, copyright, orig string) []byte {
	n := [3]uint32{}
	for i, p := range strings.SplitN(ver, ".", 3) {
		fmt.Sscan(p, &n[i])
	}
	a, b, c := n[0], n[1], n[2]
	fixed := pack([13]uint32{0xFEEF04BD, 0x10000, a<<16 | b, c << 16, a<<16 | b, c << 16, 0x3F, 0, 0x40004, 1, 0, 0, 0})
	kv := [][2]string{{"CompanyName", company}, {"FileDescription", desc}, {"FileVersion", ver + ".0"}, {"InternalName", product},
		{"LegalCopyright", copyright}, {"OriginalFilename", orig}, {"ProductName", product}, {"ProductVersion", ver + ".0"}}
	var st []byte
	for _, p := range kv {
		st = append(st, pad4(vsNode(p[0], u16z(p[1]), true, nil, -1))...)
	}
	table := vsNode("040904B0", nil, true, st, -1)
	sfi := vsNode("StringFileInfo", nil, true, pad4(table), -1)
	vfi := vsNode("VarFileInfo", nil, true, pad4(vsNode("Translation", pack(uint16(0x409), uint16(0x4B0)), false, nil, 4)), -1)
	return vsNode("VS_VERSION_INFO", fixed, false, append(pad4(sfi), pad4(vfi)...), 52)
}

const manifest = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <assemblyIdentity type="win32" name="Sharkoxy.%s" version="%s.0" processorArchitecture="amd64"/>
  <description>%s</description>
  <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3"><security><requestedPrivileges>
    <requestedExecutionLevel level="asInvoker" uiAccess="false"/>
  </requestedPrivileges></security></trustInfo>
  <compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1"><application>
    <supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/>
    <supportedOS Id="{1f676c76-80e1-4239-95bb-83d0f6d0da78}"/>
    <supportedOS Id="{4a2f28e3-53b9-4441-ba9c-d69d4a4a6e38}"/>
    <supportedOS Id="{35138b9a-5d96-4fbd-8e2d-a2440225f93a}"/>
  </application></compatibility>
  <application xmlns="urn:schemas-microsoft-com:asm.v3"><windowsSettings>
    <dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">true/pm</dpiAware>
    <dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2,PerMonitor</dpiAwareness>
    <longPathAware xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">true</longPathAware>
  </windowsSettings></application>
</assembly>
`

type res struct {
	typ, name uint32
	data      []byte
}

// build lays out a resource directory (type > name > one language) and returns the section bytes
// and the offsets of the data entries that need relocations.
func build(list []res) ([]byte, []uint32) {
	types := map[uint32][]res{}
	for _, r := range list {
		types[r.typ] = append(types[r.typ], r)
	}
	var tids []uint32
	for t := range types {
		tids = append(tids, t)
		sort.Slice(types[t], func(i, j int) bool { return types[t][i].name < types[t][j].name })
	}
	sort.Slice(tids, func(i, j int) bool { return tids[i] < tids[j] })
	off := 16 + 8*len(tids)
	tOff, nOff, dOff := map[uint32]int{}, map[[2]uint32]int{}, map[[2]uint32]int{}
	for _, t := range tids {
		tOff[t] = off
		off += 16 + 8*len(types[t])
	}
	for _, t := range tids {
		for _, r := range types[t] {
			nOff[[2]uint32{t, r.name}] = off
			off += 24
		}
	}
	for _, t := range tids {
		for _, r := range types[t] {
			dOff[[2]uint32{t, r.name}] = off
			off += 16
		}
	}
	blob := make([]byte, off)
	dir := func(pos, n int) { le.PutUint16(blob[pos+14:], uint16(n)) }
	put := func(pos int, a, b uint32) { le.PutUint32(blob[pos:], a); le.PutUint32(blob[pos+4:], b) }
	dir(0, len(tids))
	for i, t := range tids {
		put(16+8*i, t, 0x80000000|uint32(tOff[t]))
	}
	for _, t := range tids {
		dir(tOff[t], len(types[t]))
		for i, r := range types[t] {
			k := [2]uint32{t, r.name}
			put(tOff[t]+16+8*i, r.name, 0x80000000|uint32(nOff[k]))
			dir(nOff[k], 1)
			put(nOff[k]+16, 0x409, uint32(dOff[k]))
		}
	}
	var relocs []uint32
	for _, t := range tids {
		for _, r := range types[t] {
			blob = pad4(blob)
			pos := dOff[[2]uint32{t, r.name}]
			put(pos, uint32(len(blob)), uint32(len(r.data)))
			relocs = append(relocs, uint32(pos))
			blob = append(blob, r.data...)
		}
	}
	return pad4(blob), relocs
}

func main() {
	if len(os.Args) < 5 {
		fmt.Fprintln(os.Stderr, "usage: mksyso out.syso app.ico DESCRIPTION VERSION [--setup]")
		os.Exit(2)
	}
	out, icoPath, desc, ver := os.Args[1], os.Args[2], os.Args[3], os.Args[4]
	setup := len(os.Args) > 5 && os.Args[5] == "--setup"
	d, err := os.ReadFile(icoPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	n := int(le.Uint16(d[4:]))
	var list []res
	entries := pack(uint16(0), uint16(1), uint16(n))
	for i := 0; i < n; i++ {
		e := d[6+16*i:]
		size, offset := le.Uint32(e[8:]), le.Uint32(e[12:])
		list = append(list, res{3, uint32(i + 1), d[offset : offset+size]})
		entries = append(entries, e[:8]...)
		entries = append(entries, pack(size, uint16(i+1))...)
	}
	list = append(list, res{14, 3, entries})
	orig, kind := "Sharkoxy.exe", "App"
	if setup {
		orig, kind = "Sharkoxy-Setup.exe", "Setup"
	}
	list = append(list, res{16, 1, versionInfo(desc, ver, "Shahriar Rahman", "Sharkoxy", "Copyright (C) Shahriar Rahman. GPL-3.0", orig)})
	list = append(list, res{24, 1, []byte(fmt.Sprintf(manifest, kind, ver, desc))})
	sec, relocs := build(list)
	const raw = 20 + 40
	var rel []byte
	for _, r := range relocs {
		rel = append(rel, pack(r, uint32(0), uint16(3))...)
	}
	var f bytes.Buffer
	f.Write(pack(uint16(0x8664), uint16(1), uint32(0), uint32(raw+len(sec)+len(rel)), uint32(1), uint16(0), uint16(0)))
	f.Write(pack([8]byte{'.', 'r', 's', 'r', 'c'}, uint32(0), uint32(0), uint32(len(sec)), uint32(raw), uint32(raw+len(sec)), uint32(0), uint16(len(relocs)), uint16(0), uint32(0x40000040)))
	f.Write(sec)
	f.Write(rel)
	f.Write(pack([8]byte{'.', 'r', 's', 'r', 'c'}, uint32(0), int16(1), uint16(0), uint8(3), uint8(0)))
	f.Write(pack(uint32(4)))
	if err := os.WriteFile(out, f.Bytes(), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
