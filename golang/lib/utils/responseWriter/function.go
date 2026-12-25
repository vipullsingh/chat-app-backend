package responsewriter

import (
	"bytes"
	errorHandler "chatapp/lib/error"
	"encoding/json"
	"fmt"
	"net/http"
)

func SendRCPError(w http.ResponseWriter) {
	SendError(w, "RCP", "Session expired, please login again.")
}

func SendSessionError(w http.ResponseWriter) {
	SendError(w, "SessionInvalid", "Session Key validation failed.")
}

func SendError(w http.ResponseWriter, errorShortCode string, errorMsg string) {
	response := make(map[string]interface{})
	response["errorCode"] = 1
	response["errorShortCode"] = errorShortCode
	response["errorMsg"] = errorMsg
	response["data"] = ""

	// res := Response{
	// 	errorCode:      1,
	// 	errorShortCode: errorShortCode,
	// 	errogMsg:       errorMsg,
	// 	data:           "",
	// }
	w.Header().Set("Content-Type", "application/json")
	if errorShortCode == "InternalServerError" {
	}
	w.WriteHeader(http.StatusInternalServerError)

	json.NewEncoder(w).Encode(response)
}

func DownloadAsFile(w http.ResponseWriter, buf bytes.Buffer, fileName string, contentType string) {
	w.Header().Set("Access-Control-Expose-Headers", "Content-Type, Content-Disposition")
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", "attachment; filename=\""+fileName+"\"")
	w.Header().Add("Content-Length", fmt.Sprint(len(buf.Bytes())))
	w.WriteHeader(200)
	_, err := w.Write(buf.Bytes())
	if err != nil {
		SendError(w, errorHandler.ErrUnexpected.Error(), "Some error occured")
		w.WriteHeader(500)
		return
	}

}

func SendResponse(w http.ResponseWriter, data map[string]interface{}) {
	// w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(data)

}
