package handler

import (
	"chatapp/config/model"
	errorHandler "chatapp/lib/error"
	"chatapp/lib/logger"
	google_sso "chatapp/lib/sso/google"
	microsoft_sso "chatapp/lib/sso/microsoft"
	authUtils "chatapp/lib/utils/auth"
	"chatapp/lib/utils/dataextractor"
	responsewriter "chatapp/lib/utils/responseWriter"
	authService "chatapp/service/auth"
	"context"
	"net/http"
	"strings"
)

func SignUp(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	email := model.Email(r.FormValue("email"))
	pass := r.FormValue("pass")

	fname := r.FormValue("fname")
	lname := r.FormValue("lname")

	if fname == "" && lname == "" {
		nameSplit := strings.Split(name, " ")
		fname = dataextractor.ExtractFromSlice(nameSplit, 0, "")
		lname = dataextractor.ExtractFromSlice(nameSplit, 1, "")
	}

	authUtils := &authUtils.AuthUtilsImpl{}
	authHandler := authService.NewAuthHandler()
	response, err := authService.SignUpClient(ctx, fname, lname, email, pass, "", authHandler, authUtils)

	if err != nil {
		responsewriter.SendError(w, err.Error(), "Error happened")
		return
	}

	responsewriter.SendResponse(w, response)
}

func SignIn(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	email := model.Email(r.FormValue("email"))
	pass := r.FormValue("pass")
	authHandler := authService.NewAuthHandler()
	authUtils := &authUtils.AuthUtilsImpl{}
	passwordManager := &model.PasswordManagerImpl{}

	response, err := authService.SignInClient(ctx, email, pass, authHandler, authUtils, passwordManager)

	if err != nil {
		responsewriter.SendError(w, err.Error(), "Error happened")
		return
	}

	responsewriter.SendResponse(w, response)
}

func SignInWithSSO(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	source := r.FormValue("source")
	accessToken := r.FormValue("access_token")

	if source == "" {
		logger.Warn(ctx, "SSO source is empty")
		responsewriter.SendError(w, errorHandler.ErrInvalidInput.Error(), "Requires source")
		return
	}

	if accessToken == "" {
		logger.Warn(ctx, "Access token is empty")
		responsewriter.SendError(w, errorHandler.ErrInvalidInput.Error(), "Requires access token")
		return
	}

	// Struct to hold client information
	type ClientRec struct {
		Name       string
		Email      model.Email
		ProfilePic string
	}

	var clientRec ClientRec
	var err error

	// Handle different SSO providers
	switch source {
	case "google":
		clientObj, err := google_sso.VerifyAccessToken(accessToken)
		if err != nil {
			logger.Error(ctx, "Google SSO verification failed: ", err)
			responsewriter.SendError(w, err.Error(), "Error verifying Google access token")
			return
		}

		clientRec = ClientRec{
			Name:       clientObj.Name,
			Email:      model.Email(clientObj.Email),
			ProfilePic: clientObj.Picture,
		}

	case "microsoft":
		clientObj, err := microsoft_sso.VerifyAccessToken(accessToken)
		if err != nil {
			logger.Error(ctx, "Microsoft SSO verification failed: ", err)
			responsewriter.SendError(w, err.Error(), "Error verifying Microsoft access token")
			return
		}

		clientRec = ClientRec{
			Name:       clientObj.Name,
			Email:      model.Email(clientObj.Email),
			ProfilePic: "", // Initialize empty if not provided
		}

	default:
		logger.Warn(ctx, "Unsupported SSO source: "+source)
		responsewriter.SendError(w, errorHandler.ErrInvalidInput.Error(), "Unsupported SSO provider")
		return
	}

	// Ensure valid name exists
	if clientRec.Name == "" {
		logger.Error(ctx, "Retrieved empty name from SSO provider", errorHandler.ErrUnexpected)
		responsewriter.SendError(w, errorHandler.ErrUnexpected.Error(), "Error retrieving user details")
		return
	}

	// Extract first and last name correctly
	nameParts := strings.Fields(clientRec.Name)
	fname := dataextractor.ExtractFromSlice(nameParts, 0, "")
	lname := dataextractor.ExtractFromSlice(nameParts, 1, "")

	// Initialize Auth Handler and Utilities
	authUtils := &authUtils.AuthUtilsImpl{}
	authHandler := authService.NewAuthHandler()

	// Create client from SSO response
	response, err := authService.CreateClientFromSSo(ctx, fname, lname, clientRec.Email, clientRec.ProfilePic, source, authHandler, authUtils)
	if err != nil {
		logger.Error(ctx, "Failed to create client from SSO: ", err)
		responsewriter.SendError(w, err.Error(), "Error creating client")
		return
	}

	// Send response
	responsewriter.SendResponse(w, response)
}
