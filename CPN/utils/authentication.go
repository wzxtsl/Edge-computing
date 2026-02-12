package utils

import (
	"github.com/gorilla/securecookie"
)

type Cookie struct {
	UserID string
}

var (
	hashKey       = []byte("LadderCompetitionPlatform")
	blockKey      = securecookie.GenerateRandomKey(16)
	cookieManager = securecookie.New(hashKey, blockKey)
)

// CookieEncoder: 加密函数（登录时调用）
// 输入：用户ID (string) -> 输出：加密后的 Token (string)
func CookieEncoder(userId string) string {
	cookie := Cookie{
		UserID: userId,
	}
	encodedCookie, err := cookieManager.Encode("cookie", cookie)
	if err != nil {
		Logger.Errorf("UserID: %s\nError: %s", userId, err)
	}
	return encodedCookie
}

// CookieDecoder: 解密函数（每次请求时调用）
// 输入：加密后的 Token (string) -> 输出：用户ID (string)
func CookieDecoder(cookie string) string {
	decodedCookie := &Cookie{}
	err := cookieManager.Decode("cookie", cookie, decodedCookie)
	if err != nil {
		Logger.Errorf("Cookie: %s\nError: %s", cookie, err)
		return ""
	}
	return decodedCookie.UserID
}
