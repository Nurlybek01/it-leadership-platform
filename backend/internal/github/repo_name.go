package github

import (
	"strings"
)

var translit = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "e", 'ж': "zh",
	'з': "z", 'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m", 'н': "n", 'о': "o",
	'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u", 'ф': "f", 'х': "h", 'ц': "ts",
	'ч': "ch", 'ш': "sh", 'щ': "sch", 'ъ': "", 'ы': "y", 'ь': "", 'э': "e", 'ю': "yu",
	'я': "ya",
	// казахские буквы
	'ә': "a", 'ғ': "g", 'қ': "k", 'ң': "n", 'ө': "o", 'ұ': "u", 'ү': "u", 'һ': "h", 'і': "i",
}

const maxSlugLen = 40

// RepoName строит имя репозитория из названия команды: латиница, цифры и дефисы,
// плюс короткий суффикс от id команды, чтобы одинаковые названия не конфликтовали.
func RepoName(teamName, teamID string) string {
	var b strings.Builder
	lastDash := true // не начинаем с дефиса и не повторяем его
	for _, r := range strings.ToLower(teamName) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if t, ok := translit[r]; ok {
				if t != "" {
					b.WriteString(t)
					lastDash = false
				}
				continue
			}
			if !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	slug := strings.Trim(b.String(), "-")
	if len(slug) > maxSlugLen {
		slug = strings.Trim(slug[:maxSlugLen], "-")
	}
	if slug == "" {
		slug = "team"
	}
	suffix := strings.ReplaceAll(strings.ToLower(teamID), "-", "")
	if len(suffix) > 6 {
		suffix = suffix[:6]
	}
	if suffix == "" {
		return slug
	}
	return slug + "-" + suffix
}
