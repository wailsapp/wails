package datacsv

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

// SafeFileName is the file name an export suggests to the file chooser or, with no
// chooser, writes. The name can come from a view or a rule, so it is reduced to a bare
// file name: no folder, no "..", no leading dot (a hidden file), no control characters
// and none of the characters Windows refuses. It ends in ".csv". A name with nothing
// left, or one of Windows' device names (CON, NUL, COM1, COM¹ and the rest), gives way to
// fallback, which is made safe the same way.
func SafeFileName(name, fallback string) string {
	if safe := safeBase(name); safe != "" {
		return safe
	}
	if safe := safeBase(fallback); safe != "" {
		return safe
	}
	return "export.csv"
}

func safeBase(name string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == unicode.ReplacementChar {
			return -1
		}
		return r
	}, name)
	// The last part of a path, on any system: "a/b.csv" and "a\b.csv" are "b.csv",
	// and "../../x" is "x".
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"|?*`, r) {
			return -1
		}
		return r
	}, name)
	name = strings.ReplaceAll(name, "..", "")
	// Windows drops trailing dots and spaces, and a leading dot hides the file
	// elsewhere.
	name = strings.Trim(strings.TrimSpace(name), ". ")
	if name == "" {
		return ""
	}
	if !strings.EqualFold(filepath.Ext(name), ".csv") {
		name += ".csv"
	}
	stem := strings.ToUpper(strings.TrimSuffix(name, filepath.Ext(name)))
	if i := strings.IndexByte(stem, '.'); i >= 0 {
		stem = stem[:i]
	}
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "COM\u00b9", "COM\u00b2", "COM\u00b3",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9", "LPT\u00b9", "LPT\u00b2", "LPT\u00b3":
		// Windows reads a superscript one, two or three as a digit here.
		return ""
	}
	if strings.TrimSuffix(name, filepath.Ext(name)) == "" {
		return ""
	}
	return name
}

// numberedLimit is how many numbered names WriteNew tries.
const numberedLimit = 1000

// WriteNew writes data to a new file named name in dir, and returns its path. It never
// replaces a file: when name is taken it tries "name (2).csv", "name (3).csv" and so
// on, creating the file only if it does not exist, so a file made meanwhile is not
// replaced either. It is how an export writes where no chooser asked.
func WriteNew(dir, name string, data []byte) (string, error) {
	name = SafeFileName(name, "export.csv")
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for n := 1; n <= numberedLimit; n++ {
		candidate := name
		if n > 1 {
			candidate = fmt.Sprintf("%s (%d)%s", stem, n, ext)
		}
		path := filepath.Join(dir, candidate)
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if _, err := file.Write(data); err != nil {
			file.Close()
			os.Remove(path)
			return "", err
		}
		if err := file.Close(); err != nil {
			return "", err
		}
		return path, nil
	}
	return "", fmt.Errorf("%s and %d numbered names like it are taken in %s", name, numberedLimit-1, dir)
}

// WriteWhole writes data to path, which a file chooser picked, asking first if it was
// taken. The file appears, or is replaced, whole: data goes to a hidden file beside it,
// which then takes its name, so a reader never sees half a file and a failed write
// leaves the old one as it was. A replaced file keeps its permissions, and a link
// stays a link: the file it names is replaced so. Two are written in place, as
// os.WriteFile writes, as nothing can be put beside them: a path that is no file, such
// as a device, and a file in a folder that takes no new file, as a sandboxed app may
// be given the file a chooser picked and not its folder. A write there that fails part
// way can leave the file cut short.
func WriteWhole(path string, data []byte) error {
	perm, replacing := fs.FileMode(0o644), false
	if info, err := os.Lstat(path); err == nil {
		if info.Mode()&fs.ModeSymlink != 0 {
			if target, err := filepath.EvalSymlinks(path); err == nil {
				return WriteWhole(target, data)
			}
		}
		if !info.Mode().IsRegular() {
			return os.WriteFile(path, data, 0o644)
		}
		perm, replacing = info.Mode().Perm(), true
	}
	dir, base := filepath.Split(path)
	if dir == "" {
		dir = "."
	}
	var temp *os.File
	var err error
	for n := range 100 {
		temp, err = os.OpenFile(filepath.Join(dir, fmt.Sprintf(".%s-%d-%d.part", base, os.Getpid(), time.Now().UnixNano()+int64(n))), os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
		if !errors.Is(err, fs.ErrExist) {
			break
		}
	}
	if err != nil {
		return os.WriteFile(path, data, 0o644)
	}
	name := temp.Name()
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		os.Remove(name)
		return err
	}
	if err := temp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	if replacing {
		// OpenFile's mode is less the umask: the replaced file's is kept.
		if err := os.Chmod(name, perm); err != nil {
			os.Remove(name)
			return err
		}
	}
	if err := os.Rename(name, path); err != nil {
		os.Remove(name)
		return err
	}
	return nil
}

// FallbackDir is the folder an export with no chooser writes to: the person's
// Downloads folder, or else their home folder.
func FallbackDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if downloads := filepath.Join(home, "Downloads"); isDir(downloads) {
		return downloads, nil
	}
	return home, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
