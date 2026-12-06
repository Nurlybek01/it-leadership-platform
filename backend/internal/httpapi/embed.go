package httpapi

import (
	"net/url"
	"regexp"
	"strings"
)

var (
	youtubeIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
	vimeoIDRe   = regexp.MustCompile(`^[0-9]{5,12}$`)
)

// embedURL превращает обычную ссылку YouTube/Vimeo в безопасный embed-адрес.
// В iframe попадает только адрес, собранный нами из проверенного ID.
func embedURL(raw string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return "", false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	segs := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch host {
	case "youtu.be":
		if youtubeIDRe.MatchString(segs[0]) {
			return "https://www.youtube-nocookie.com/embed/" + segs[0], true
		}
	case "youtube.com", "m.youtube.com", "music.youtube.com":
		id := ""
		switch {
		case u.Path == "/watch":
			id = u.Query().Get("v")
		case len(segs) == 2 && (segs[0] == "embed" || segs[0] == "shorts" || segs[0] == "live"):
			id = segs[1]
		}
		if youtubeIDRe.MatchString(id) {
			return "https://www.youtube-nocookie.com/embed/" + id, true
		}
	case "vimeo.com", "player.vimeo.com":
		id := segs[len(segs)-1]
		if segs[0] == "video" && len(segs) > 1 {
			id = segs[1]
		}
		if vimeoIDRe.MatchString(id) {
			return "https://player.vimeo.com/video/" + id, true
		}
	}
	return "", false
}
