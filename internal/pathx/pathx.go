// Package pathx holds OS-independent path helpers. Playlists written on Windows
// contain Windows paths even when inspected on Linux (and vice versa), so all
// string logic here is pure and does not depend on the host OS.
package pathx

import "strings"

var archiveExts = []string{".zip", ".7z", ".rar", ".tar", ".gz", ".tgz", ".apk"}

// SplitArchive splits "dir/archive.zip#inner.rom" into container and inner part.
// A '#' is only treated as the separator when the text before it ends in an
// archive extension, so folders containing '#' keep working.
func SplitArchive(p string) (container, inner string, ok bool) {
	for i := 0; i < len(p); i++ {
		if p[i] != '#' {
			continue
		}
		pre := strings.ToLower(p[:i])
		for _, ext := range archiveExts {
			if strings.HasSuffix(pre, ext) {
				return p[:i], p[i+1:], true
			}
		}
	}
	return p, "", false
}

// IsWindows reports whether p looks like a Windows path (drive letter, UNC, or
// backslash separators without any forward slash).
func IsWindows(p string) bool {
	if len(p) >= 2 && p[1] == ':' && (p[0] >= 'a' && p[0] <= 'z' || p[0] >= 'A' && p[0] <= 'Z') {
		return true
	}
	if strings.HasPrefix(p, `\\`) {
		return true
	}
	return strings.Contains(p, `\`) && !strings.Contains(p, "/")
}

// Norm returns a comparison key: Windows paths are lower-cased with '/' separators,
// other paths are kept as is. Trailing separators are dropped. The archive part
// after '#' is kept verbatim.
func Norm(p string) string {
	container, inner, ok := SplitArchive(p)
	var s string
	if IsWindows(container) {
		s = strings.ToLower(strings.ReplaceAll(container, `\`, "/"))
	} else {
		s = container
	}
	if len(s) > 1 {
		s = strings.TrimRight(s, "/")
	}
	if ok {
		s += "#" + inner
	}
	return s
}

func trimSeps(s string, win bool) string {
	if win {
		return strings.TrimRight(s, `/\`)
	}
	return strings.TrimRight(s, "/")
}

// Remap rewrites the leading directory prefix old of p to new. Matching happens on
// whole path components; Windows prefixes ignore case and treat '\' and '/' alike.
// Separators of the remainder are converted to the style of new. Anything after an
// archive '#' is left untouched. It returns false when p does not start with old.
func Remap(p, old, new string) (string, bool) {
	container, inner, isArc := SplitArchive(p)
	tail := ""
	if isArc {
		tail = "#" + inner
	}
	win := IsWindows(old)
	oldT := trimSeps(old, win)
	rootOnly := oldT == "" && old != "" && !win // old was "/"
	if oldT == "" && !rootOnly {
		return p, false
	}
	cn, on := container, oldT
	if win {
		cn = strings.ReplaceAll(container, `\`, "/")
		on = strings.ReplaceAll(oldT, `\`, "/")
	}
	if len(cn) < len(on) || !strings.EqualFold(cn[:len(on)], on) {
		return p, false
	}
	if !win && cn[:len(on)] != on { // Linux paths are case-sensitive
		return p, false
	}
	rest := container[len(on):]
	if rootOnly {
		if !strings.HasPrefix(container, "/") {
			return p, false
		}
		rest = container
	} else if rest != "" && rest[0] != '/' && !(win && rest[0] == '\\') {
		return p, false
	}
	newWin := IsWindows(new)
	newT := trimSeps(new, newWin)
	switch {
	case newWin:
		rest = strings.ReplaceAll(rest, "/", `\`)
	case win || strings.Contains(rest, `\`) && IsWindows(container):
		rest = strings.ReplaceAll(rest, `\`, "/")
	}
	return newT + rest + tail, true
}
