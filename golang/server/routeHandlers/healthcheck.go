package handler

import (
	responsewriter "chatapp/lib/utils/responseWriter"
	"context"
	"fmt"
	"net/http"
)

func HealthCheck(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	response := make(map[string]interface{})
	response["check"] = 1
	fmt.Println(ctx,"a;ldkjfaosdjfa;osjfpao;skfj;o")
	responsewriter.SendResponse(w, response)

}
