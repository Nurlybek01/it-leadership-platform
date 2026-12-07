package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"backend/internal/store"
)

const signedURLTTL = 6 * time.Hour

func (a *API) sign(id string, exp int64, userID string) string {
	mac := hmac.New(sha256.New, a.cfg.JWTSecret)
	mac.Write([]byte("file:" + id + ":" + strconv.FormatInt(exp, 10) + ":" + userID))
	return hex.EncodeToString(mac.Sum(nil))
}

func (a *API) signLegacy(id string, exp int64) string {
	mac := hmac.New(sha256.New, a.cfg.JWTSecret)
	mac.Write([]byte("file:" + id + ":" + strconv.FormatInt(exp, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}

func (a *API) fileURL(id, userID string) string {
	exp := time.Now().Add(signedURLTTL).Unix()
	query := url.Values{}
	query.Set("exp", strconv.FormatInt(exp, 10))
	query.Set("sig", a.sign(id, exp, userID))
	if userID != "" {
		query.Set("uid", userID)
	}
	return "/api/files/" + id + "?" + query.Encode()
}

func (a *API) verifySignature(id string, r *http.Request) bool {
	exp, err := strconv.ParseInt(r.URL.Query().Get("exp"), 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return false
	}
	signature := []byte(r.URL.Query().Get("sig"))
	userID := r.URL.Query().Get("uid")
	if hmac.Equal(signature, []byte(a.sign(id, exp, userID))) {
		return true
	}
	return userID == "" && hmac.Equal(signature, []byte(a.signLegacy(id, exp)))
}

// withURLs заполняет URL вложений: подписанный для файлов, embed для ссылок.
func (a *API) withURLs(list []store.Attachment, user store.User) []store.Attachment {
	trackingUserID := ""
	if user.Role == store.RoleStudent {
		trackingUserID = user.ID
	}
	for i := range list {
		if list[i].Kind == store.KindVideoLink {
			list[i].URL = list[i].External
		} else {
			list[i].URL = a.fileURL(list[i].ID, trackingUserID)
		}
	}
	return list
}
