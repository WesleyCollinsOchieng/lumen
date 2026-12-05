package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode/utf16"
)

// Reads the title, artist, album, year, genre and cover picture embedded in
// MP3 (ID3v2) and FLAC files, without any outside library.

type audioTags struct {
	Title, Artist, Album, Year, Genre string
	Pic                               []byte
	PicMime                           string
}

var genreNumRe = regexp.MustCompile(`^\(?\d+\)?$`)

func readTags(path string) audioTags {
	f, err := os.Open(path)
	if err != nil {
		return audioTags{}
	}
	defer f.Close()
	head := make([]byte, 10)
	if _, err := io.ReadFull(f, head); err != nil {
		return audioTags{}
	}
	switch {
	case string(head[:3]) == "ID3":
		return readID3(f, head)
	case string(head[:4]) == "fLaC":
		f.Seek(4, io.SeekStart)
		return readFLAC(f)
	}
	return audioTags{}
}

func syncsafe(b []byte) int {
	return int(b[0]&0x7f)<<21 | int(b[1]&0x7f)<<14 | int(b[2]&0x7f)<<7 | int(b[3]&0x7f)
}

// decodeText turns an ID3 text payload (first byte = encoding) into a string.
func decodeText(enc byte, b []byte) string {
	var s string
	switch enc {
	case 1, 2: // UTF-16 with BOM, UTF-16BE
		be := enc == 2
		if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
			be, b = true, b[2:]
		} else if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
			be, b = false, b[2:]
		}
		u := make([]uint16, 0, len(b)/2)
		for i := 0; i+1 < len(b); i += 2 {
			if be {
				u = append(u, uint16(b[i])<<8|uint16(b[i+1]))
			} else {
				u = append(u, uint16(b[i+1])<<8|uint16(b[i]))
			}
		}
		s = string(utf16.Decode(u))
	case 3:
		s = string(b)
	default: // ISO-8859-1
		r := make([]rune, len(b))
		for i, c := range b {
			r[i] = rune(c)
		}
		s = string(r)
	}
	s = strings.Split(s, "\x00")[0]
	return strings.TrimSpace(s)
}

// cutTerminated splits off a zero-terminated string in the given encoding.
func cutTerminated(enc byte, b []byte) (string, []byte) {
	if enc == 1 || enc == 2 {
		for i := 0; i+1 < len(b); i += 2 {
			if b[i] == 0 && b[i+1] == 0 {
				return decodeText(enc, b[:i]), b[i+2:]
			}
		}
		return decodeText(enc, b), nil
	}
	i := bytes.IndexByte(b, 0)
	if i < 0 {
		return decodeText(enc, b), nil
	}
	return decodeText(enc, b[:i]), b[i+1:]
}

func readID3(f *os.File, head []byte) audioTags {
	var t audioTags
	ver, flags := head[3], head[5]
	size := syncsafe(head[6:10])
	if size <= 0 || size > 32<<20 {
		return t
	}
	body := make([]byte, size)
	if _, err := io.ReadFull(f, body); err != nil {
		return t
	}
	if flags&0x80 != 0 { // whole-tag unsynchronisation
		body = bytes.ReplaceAll(body, []byte{0xFF, 0x00}, []byte{0xFF})
	}
	pos := 0
	if flags&0x40 != 0 && len(body) > 4 { // extended header
		if ver == 4 {
			pos = syncsafe(body[:4])
		} else {
			pos = int(binary.BigEndian.Uint32(body[:4])) + 4
		}
	}
	idLen, hdrLen := 4, 10
	if ver == 2 {
		idLen, hdrLen = 3, 6
	}
	names := map[string]string{"TIT2": "title", "TT2": "title", "TPE1": "artist", "TP1": "artist", "TPE2": "albumartist", "TP2": "albumartist",
		"TALB": "album", "TAL": "album", "TYER": "year", "TYE": "year", "TDRC": "year", "TCON": "genre", "TCO": "genre"}
	albumArtist := ""
	for pos+hdrLen <= len(body) {
		id := string(body[pos : pos+idLen])
		if id[0] == 0 {
			break
		}
		var n int
		switch ver {
		case 2:
			n = int(body[pos+3])<<16 | int(body[pos+4])<<8 | int(body[pos+5])
		case 4:
			n = syncsafe(body[pos+4 : pos+8])
		default:
			n = int(binary.BigEndian.Uint32(body[pos+4 : pos+8]))
		}
		pos += hdrLen
		if n <= 0 || pos+n > len(body) {
			break
		}
		data := body[pos : pos+n]
		pos += n
		if field, ok := names[id]; ok && len(data) > 1 {
			v := decodeText(data[0], data[1:])
			switch field {
			case "title":
				t.Title = v
			case "artist":
				t.Artist = v
			case "albumartist":
				albumArtist = v
			case "album":
				t.Album = v
			case "year":
				if len(v) >= 4 {
					t.Year = v[:4]
				}
			case "genre":
				v = strings.TrimSpace(parenRe.ReplaceAllString(v, ""))
				if !genreNumRe.MatchString(v) {
					t.Genre = v
				}
			}
			continue
		}
		if (id == "APIC" || id == "PIC") && len(data) > 4 && (t.Pic == nil || data[1] == 3) {
			enc, rest := data[0], data[1:]
			mime := "image/jpeg"
			if id == "PIC" {
				if strings.EqualFold(string(rest[:3]), "PNG") {
					mime = "image/png"
				}
				rest = rest[3:]
			} else {
				i := bytes.IndexByte(rest, 0)
				if i < 0 {
					continue
				}
				if m := strings.ToLower(string(rest[:i])); strings.Contains(m, "png") {
					mime = "image/png"
				}
				rest = rest[i+1:]
			}
			if len(rest) < 2 {
				continue
			}
			picType := rest[0]
			_, img := cutTerminated(enc, rest[1:])
			if len(img) > 100 && (t.Pic == nil || picType == 3) { // 3 = front cover
				t.Pic, t.PicMime = img, mime
			}
		}
	}
	if t.Artist == "" {
		t.Artist = albumArtist
	}
	return t
}

func readFLAC(f *os.File) audioTags {
	var t audioTags
	hdr := make([]byte, 4)
	for i := 0; i < 64; i++ {
		if _, err := io.ReadFull(f, hdr); err != nil {
			return t
		}
		last, typ := hdr[0]&0x80 != 0, hdr[0]&0x7f
		n := int(hdr[1])<<16 | int(hdr[2])<<8 | int(hdr[3])
		if typ != 4 && typ != 6 || n > 32<<20 {
			if _, err := f.Seek(int64(n), io.SeekCurrent); err != nil {
				return t
			}
		} else {
			b := make([]byte, n)
			if _, err := io.ReadFull(f, b); err != nil {
				return t
			}
			if typ == 4 {
				flacComments(b, &t)
			} else {
				flacPicture(b, &t)
			}
		}
		if last {
			break
		}
	}
	return t
}

func flacComments(b []byte, t *audioTags) {
	le := binary.LittleEndian
	if len(b) < 8 {
		return
	}
	p := 4 + int(le.Uint32(b))
	if p+4 > len(b) {
		return
	}
	count := int(le.Uint32(b[p:]))
	p += 4
	for i := 0; i < count && p+4 <= len(b); i++ {
		n := int(le.Uint32(b[p:]))
		p += 4
		if p+n > len(b) {
			return
		}
		kv := string(b[p : p+n])
		p += n
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		switch strings.ToUpper(k) {
		case "TITLE":
			t.Title = v
		case "ARTIST":
			t.Artist = v
		case "ALBUMARTIST":
			if t.Artist == "" {
				t.Artist = v
			}
		case "ALBUM":
			t.Album = v
		case "DATE", "YEAR":
			if len(v) >= 4 {
				t.Year = v[:4]
			}
		case "GENRE":
			t.Genre = v
		}
	}
}

func flacPicture(b []byte, t *audioTags) {
	be := binary.BigEndian
	if len(b) < 32 {
		return
	}
	typ := be.Uint32(b)
	p := 4
	ml := int(be.Uint32(b[p:]))
	p += 4
	if p+ml > len(b) {
		return
	}
	mime := string(b[p : p+ml])
	p += ml
	if p+4 > len(b) {
		return
	}
	p += 4 + int(be.Uint32(b[p:])) + 16
	if p+4 > len(b) {
		return
	}
	n := int(be.Uint32(b[p:]))
	p += 4
	if p+n > len(b) || n < 100 {
		return
	}
	if t.Pic == nil || typ == 3 {
		t.Pic, t.PicMime = b[p:p+n], mime
	}
}
