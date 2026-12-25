package authUtils

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	serverconfig "chatapp/config/serverConfig"
	"chatapp/lib/logger"
	commonUtils "chatapp/lib/utils/common"
	errorHandler "chatapp/lib/utils/responseWriter/error"

	"github.com/golang-jwt/jwt/v5"
)

//login

func Authenticate(ctx context.Context, req *http.Request) (context.Context, bool, error) {
	// login = pkey + userwork + uid + sid + when + update_time
	prefixStr := commonUtils.GetPrefixStr(ctx)

	uid := commonUtils.GetReqDataAny(req, prefixStr+"uid")
	sid := commonUtils.GetReqDataAny(req, prefixStr+"sid")

	updateTime, err := url.QueryUnescape(commonUtils.GetReqDataAny(req, prefixStr+"update_time"))
	if err != nil {
		return ctx, false, nil
	}

	v := commonUtils.GetAuthKey() + commonUtils.GetReqDataAny(req, prefixStr+"userwork") + uid + sid +
		commonUtils.GetReqDataAny(req, prefixStr+"when") + updateTime

	l := commonUtils.GetReqDataAny(req, prefixStr+"login")

	if l == commonUtils.GetMD5Hash(v) {
		ctx = commonUtils.SetContext(ctx, "sid", sid)
		ctx = commonUtils.SetContext(ctx, "uid", uid)
		return ctx, true, nil
	}
	return ctx, false, nil
}

func AuthenticateToken(ctx context.Context, req *http.Request) (context.Context, bool, error) {
	token := commonUtils.GetReqDataAny(req, "Authorization")

	if strings.HasPrefix(token, "Bearer ") {
		token = strings.TrimPrefix(token, "Bearer ")
	} else {
		return ctx, false, errorHandler.ErrInvalidToken
	}

	tokenxp, ok := VerifyAndParseToken(token)
	if !ok {
		return ctx, false, errorHandler.ErrInvalidToken
	}

	payload, isOkPayload := tokenxp["payload"].(map[string]interface{})

	if !isOkPayload {
		return ctx, false, errorHandler.ErrInvalidToken
	}

	uid, idOk := payload["_id"].(string)
	uEmail, emailOk := payload["email"].(string)

	if !idOk || !emailOk {
		return ctx, false, errorHandler.ErrInvalidToken
	}

	ctx = commonUtils.SetContext(ctx, "uid", uid)
	ctx = commonUtils.SetContext(ctx, "uEmail", uEmail)

	return ctx, true, nil
}

func ValidateSess(ctx context.Context, req *http.Request) (context.Context, bool, error) {
	// login = pkey + userwork + uid + sid + when + update_time

	prefixStr := commonUtils.GetPrefixStr(ctx)

	sessId := commonUtils.GetReqDataAny(req, prefixStr+"sessid")

	key := commonUtils.GetAuthKey() + commonUtils.GetReqDataAny(req, prefixStr+"when")

	if sessId == commonUtils.GetMD5Hash(key) {
		return ctx, true, nil
	}
	return ctx, false, nil
}

type AuthUtils interface {
	CreateLoginToken(clientRec map[string]interface{}) (string, error)
}

func NewAuthUtils() AuthUtils {
	// Return an instance that implements the AuthUtils interface
	return &AuthUtilsImpl{}
}

type AuthUtilsImpl struct{}

func (a *AuthUtilsImpl) CreateLoginToken(payload map[string]interface{}) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"payload": payload,
			"exp":     time.Now().Add(time.Hour * 24).Unix(),
		})

	tokenString, err := token.SignedString(serverconfig.SecretKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func VerifyAndParseToken(tokenString string) (jwt.MapClaims, bool) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return serverconfig.SecretKey, nil
	})

	if err != nil {
		return nil, false
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, true
	} else {
		logger.Info(context.Background(), "Invalid JWT Token")
		return nil, false
	}
}
