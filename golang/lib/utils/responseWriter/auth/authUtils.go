package authUtils

import (
	"context"
	"net/http"
	"net/url"

	//"github.com/davidbyttow/govips/v2/vips"
	//"github.com/llgcode/draw2d/draw2dimg"
	//"github.com/rogpeppe/misc/svg"

	commonUtils "chatapp/lib/utils/common"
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
