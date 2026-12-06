package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"

	"backend/internal/store"
)

const signedURLTTL = 6 * time.Hour

func (a *API) sign(id string, exp int64) string {
	mac := hmac.New(sha256.New, a.cfg.JWTSecret)
	mac.Write([]byte("file:" + id + ":" + strconv.FormatInt(exp, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}

func (a *API) fileURL(id string) string {
	exp := time.Now().Add(signedURLTTL).Unix()
	return "/api/files/" + id + "?exp=" + strconv.FormatInt(exp, 10) + "&sig=" + a.sign(id, exp)
}

func (a *API) verifySignature(id string, r *http.Request) bool {
	exp, err := strconv.ParseInt(r.URL.Query().Get("exp"), 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return false
	}
	return hmac.Equal([]byte(r.URL.Query().Get("sig")), []byte(a.sign(id, exp)))
}

// withURLs заполняет URL вложений: подписанный для файлов, embed для ссылок.
func (a *API) withURLs(list []store.Attachment) []store.Attachment {
	for i := range list {
		if list[i].Kind == store.KindVideoLink {
			list[i].URL = list[i].External
		} else {
			list[i].URL = a.fileURL(list[i].ID)
		}
	}
	return list
}
