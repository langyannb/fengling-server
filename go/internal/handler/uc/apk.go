package uchandler

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"regexp"
	"strings"
	"unicode/utf16"

	uploadhandler "github.com/fengling/share-server/internal/handler/upload"
)

// apkInfo mirrors ApkParser::parse()'s array. Icon extraction follows the
// filename heuristic only: resources.arsc lookup is not ported, so an APK
// whose icon is only reachable by resource id reports no icon.
type apkInfo struct {
	Package     string
	VersionName string
	VersionCode int64
	IconData    []byte
	IconExt     string
	IconPath    string
	Error       string
}

func parseAPK(data []byte) apkInfo {
	out := apkInfo{IconExt: "png"}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		out.Error = "APK 打开失败"
		return out
	}
	manifest := readZipEntry(zr, "AndroidManifest.xml")
	if len(manifest) == 0 {
		out.Error = "APK 内没有 AndroidManifest.xml"
		return out
	}
	m := parseManifest(manifest)
	out.Package = m.packageName
	out.VersionName = m.versionName
	out.VersionCode = m.versionCode
	if icon := pickIcon(zr); icon != nil {
		out.IconData = icon.data
		out.IconExt = icon.ext
		out.IconPath = icon.path
	}
	return out
}

func readZipEntry(zr *zip.Reader, name string) []byte {
	for _, f := range zr.File {
		if strings.TrimPrefix(f.Name, "/") != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil
		}
		defer rc.Close()
		var buf bytes.Buffer
		if _, err := buf.ReadFrom(rc); err != nil {
			return nil
		}
		return buf.Bytes()
	}
	return nil
}

// ---------- binary AXML (ported from apk.php) ----------

type manifestInfo struct {
	packageName string
	versionName string
	versionCode int64
}

func parseManifest(d []byte) manifestInfo {
	var out manifestInfo
	if len(d) < 16 || u32(d, 0) != 0x00080003 {
		return out
	}
	var strs []string
	off := 8
	for off+8 <= len(d) {
		typ := u16(d, off)
		size := int(u32(d, off+4))
		if size < 8 || off+size > len(d) {
			break
		}
		switch {
		case typ == 0x0001:
			strs = readStrings(d, off)
		case typ == 0x0102 && off+36 <= len(d):
			name := strAt(strs, u32(d, off+20))
			if name == "manifest" || name == "application" {
				attrStart := int(u16(d, off+24))
				attrCount := int(u16(d, off+28))
				ap := off + 16 + attrStart
				for i := 0; i < attrCount; i++ {
					a := ap + i*20
					if a+20 > len(d) {
						break
					}
					aname := strAt(strs, u32(d, a+4))
					raw := u32(d, a+8)
					data := u32(d, a+16)
					val := ""
					if raw != 0xFFFFFFFF {
						val = strAt(strs, raw)
					}
					if name == "manifest" {
						switch aname {
						case "package":
							out.packageName = val
						case "versionName":
							if val != "" {
								out.versionName = val
							} else {
								out.versionName = itoa(int(data))
							}
						case "versionCode":
							out.versionCode = int64(data)
						}
					}
				}
			}
		}
		off += size
	}
	return out
}

func readStrings(d []byte, base int) []string {
	count := int(u32(d, base+8))
	flags := u32(d, base+16)
	strStart := int(u32(d, base+20))
	utf8Pool := flags&0x100 != 0
	offArr := base + 28
	dataBase := base + strStart
	out := make([]string, 0, count)
	for i := 0; i < count; i++ {
		p := offArr + i*4
		if p+4 > len(d) {
			break
		}
		o := dataBase + int(u32(d, p))
		if o < 0 || o >= len(d) {
			out = append(out, "")
			continue
		}
		if utf8Pool {
			u8var(d, &o)
			blen := u8var(d, &o)
			if o > len(d) {
				o = len(d)
			}
			if blen < 0 {
				blen = 0
			}
			if o+blen > len(d) {
				blen = len(d) - o
			}
			out = append(out, string(d[o:o+blen]))
			continue
		}
		clen := u16var(d, &o)
		if o > len(d) {
			out = append(out, "")
			continue
		}
		if clen < 0 {
			clen = 0
		}
		if o+clen*2 > len(d) {
			clen = (len(d) - o) / 2
		}
		out = append(out, decodeUTF16LE(d[o:o+clen*2]))
	}
	return out
}

func strAt(strs []string, idx uint32) string {
	if int(idx) < len(strs) {
		return strs[idx]
	}
	return ""
}

func decodeUTF16LE(raw []byte) string {
	if len(raw)%2 != 0 {
		raw = raw[:len(raw)-1]
	}
	u := make([]uint16, len(raw)/2)
	for i := range u {
		u[i] = binary.LittleEndian.Uint16(raw[i*2:])
	}
	return string(utf16.Decode(u))
}

func u8var(d []byte, o *int) int {
	if *o >= len(d) {
		return 0
	}
	v := int(d[*o])
	*o++
	if v&0x80 != 0 {
		if *o >= len(d) {
			return v & 0x7f
		}
		v = ((v & 0x7f) << 8) | int(d[*o])
		*o++
		if v&0x8000 != 0 {
			if *o >= len(d) {
				return v & 0x7fff
			}
			v = ((v & 0x7fff) << 8) | int(d[*o])
			*o++
		}
	}
	return v
}

func u16var(d []byte, o *int) int {
	if *o+2 > len(d) {
		return 0
	}
	v := int(u16(d, *o))
	*o += 2
	if v&0x8000 != 0 {
		if *o+2 > len(d) {
			return v & 0x7fff
		}
		v = ((v & 0x7fff) << 16) | int(u16(d, *o))
		*o += 2
	}
	return v
}

func u16(d []byte, o int) uint16 {
	if o+2 > len(d) {
		return 0
	}
	return binary.LittleEndian.Uint16(d[o:])
}

func u32(d []byte, o int) uint32 {
	if o+4 > len(d) {
		return 0
	}
	return binary.LittleEndian.Uint32(d[o:])
}

// ---------- icon picking (filename heuristic) ----------

type iconCandidate struct {
	path string
	ext  string
	dens int
}

type pickedIcon struct {
	data []byte
	ext  string
	path string
}

var iconPathRe = regexp.MustCompile(`(?i)^res/(mipmap|drawable)[^/]*/([^/]+)\.(png|webp|jpg)$`)

var densityWeights = []struct {
	key   string
	value int
}{
	{"xxxhdpi", 60}, {"xxhdpi", 50}, {"xhdpi", 40}, {"hdpi", 30}, {"mdpi", 20}, {"nodpi", 10},
}

func pickIcon(zr *zip.Reader) *pickedIcon {
	var exact, round, other, fore, back []iconCandidate
	for _, f := range zr.File {
		m := iconPathRe.FindStringSubmatch(f.Name)
		if m == nil {
			continue
		}
		base := strings.ToLower(m[2])
		dens := 0
		for _, d := range densityWeights {
			if strings.Contains(f.Name, d.key) {
				dens = d.value
				break
			}
		}
		item := iconCandidate{path: f.Name, ext: strings.ToLower(m[3]), dens: dens}
		switch {
		case strings.Contains(base, "monochrome"):
			continue
		case strings.Contains(base, "fore"):
			fore = append(fore, item)
			continue
		case strings.Contains(base, "back"):
			back = append(back, item)
			continue
		}
		isLauncher := strings.Contains(base, "ic_launcher") || strings.Contains(base, "app_icon") ||
			strings.Contains(base, "ic_icon") || base == "icon"
		if !isLauncher {
			continue
		}
		switch {
		case base == "ic_launcher" || base == "app_icon" || base == "icon":
			exact = append(exact, item)
		case strings.Contains(base, "round"):
			round = append(round, item)
		default:
			other = append(other, item)
		}
	}
	for _, group := range [][]iconCandidate{exact, round, other} {
		if got := bestOfGroup(zr, group); got != nil {
			return got
		}
	}
	// Adaptive layers are not ported: report no icon instead of a half icon.
	_ = fore
	_ = back
	return nil
}

func bestOfGroup(zr *zip.Reader, group []iconCandidate) *pickedIcon {
	if len(group) == 0 {
		return nil
	}
	// Stable sort by density descending, then inspect the first six.
	sorted := append([]iconCandidate(nil), group...)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j].dens > sorted[j-1].dens; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	if len(sorted) > 6 {
		sorted = sorted[:6]
	}
	var best *pickedIcon
	bestPx := -1
	for _, c := range sorted {
		data := readZipEntry(zr, c.path)
		if len(data) == 0 {
			continue
		}
		info, err := uploadhandler.InspectImage(data)
		if err != nil {
			continue
		}
		if px := info.Width * info.Height; px > bestPx {
			bestPx = px
			best = &pickedIcon{data: data, ext: c.ext, path: c.path}
		}
	}
	return best
}
