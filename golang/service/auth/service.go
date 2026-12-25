package authService

import (
	"chatapp/config/model"
	errorHandler "chatapp/lib/error"
	ipUtils "chatapp/lib/ip"
	"context"

	"chatapp/lib/logger"
	authUtils "chatapp/lib/utils/auth"
)

func SignUpClient(ctx context.Context, fname string, lname string, email model.Email,
	 pass string, source string, authHandler AuthHandler, authUtils authUtils.AuthUtils) (clientRec map[string]interface{}, err error) {

	if fname == "" {
		logger.Error(ctx, "Fname cannot be empty", errorHandler.ErrInvalidInput)
		return clientRec, errorHandler.ErrInvalidInput
	}
	if lname == "" {
		logger.Error(ctx, "Lname cannot be empty", errorHandler.ErrInvalidInput)
		return clientRec, errorHandler.ErrInvalidInput
	}
	if email == "" || !email.IsValid() {
		logger.Error(ctx, "Invalid email", errorHandler.ErrInvalidInput)
		return nil, errorHandler.ErrInvalidInput
	}
	if pass == "" {
		return nil, errorHandler.ErrInvalidInput
	}

	//  Extract IP info from context
	var ipStr string
	if ipInfo, ok := ctx.Value("ip").(*ipUtils.IPInfo); ok && ipInfo != nil {
		ipStr = ipInfo.IP // assuming ipInfo has a field named IP
	} else {
		ipStr = "unknown"
	}

	// Extract device info (optional)
	var deviceInfo map[string]string
	if dev, ok := ctx.Value("device").(map[string]string); ok {
		deviceInfo = dev
	} else {
		deviceInfo = map[string]string{}
	}

	// check if account exists
	isAccountAlreadyExists, err := authHandler.CheckIfAccountExists(ctx, email)
	if isAccountAlreadyExists || err != nil {
		logger.Error(ctx, "Client already exists", err)
		return nil, errorHandler.ErrRecExists
	}

	passHash := model.Password(pass).ToHash()

	// Pass IP to insert
	clientID, err := authHandler.InsertClient(ctx, fname, lname, email, passHash, source, ipStr)
	if err != nil {
		logger.Error(ctx, "Account already exists", err)
		return nil, errorHandler.ErrRecExists
	}

	clientRec, err = authHandler.CheckAccountForLogin(ctx, email)
	if err != nil {
		logger.Error(ctx, "Account does not exists", err)
		return nil, errorHandler.ErrNoData
	}

	token, err := authUtils.CreateLoginToken(clientRec)
	if err != nil {
		logger.Error(ctx, "Error in creating token", err)
		return nil, errorHandler.ErrNoData
	}

	// Construct response
	response := map[string]interface{}{
		"token":   token,
		"id":      clientID,
		"fname":   clientRec["fname"],
		"lname":   clientRec["lname"],
		"ip":      ipStr,
		"device":  deviceInfo,
		"email":   clientRec["email"],
		"pro_img": clientRec["pro_img"],
	}

	return response, nil
}

func SignInClient(ctx context.Context, email model.Email, pass string, authHandler AuthHandler,
	authUtils authUtils.AuthUtils, passwordManager model.PasswordManager) (clientRec map[string]interface{}, err error) {

	if email == "" || !email.IsValid() {
		return nil, errorHandler.ErrInvalidInput
	}
	if pass == "" {
		return nil, errorHandler.ErrInvalidInput
	}

	clientRec, err = authHandler.CheckAccountForLogin(ctx, email)
	if err != nil {
		logger.Error(ctx, "Account does not exists", err)
		return nil, errorHandler.ErrNoData
	}

	isValidPassword := passwordManager.IsValid(pass, clientRec["pass_hash"].(string))
	if !isValidPassword {
		logger.Error(ctx, "Password does not matched", err)
		return nil, errorHandler.ErrInvalidInput
	}

	token, err := authUtils.CreateLoginToken(clientRec)
	if err != nil {
		logger.Error(ctx, "Error in creating token", err)
		return nil, errorHandler.ErrNoData
	}

	var response = make(map[string]interface{})
	response["token"] = token
	response["fname"] = clientRec["fname"]
	response["lname"] = clientRec["lname"]
	response["ip"] = clientRec["ip"]
	response["device"] = clientRec["device"]
	response["email"] = clientRec["email"]
	response["pro_img"] = clientRec["pro_img"]

	return response, nil
}

func CreateClientFromSSo(ctx context.Context, fname string, lname string, email model.Email, profilePic string, source string, authHandler AuthHandler,
	authUtils authUtils.AuthUtils) (clientRec map[string]interface{}, err error) {

	clientRec, err = authHandler.CheckAccountForLogin(ctx, email)
	if err != nil {
		passHash := model.Password(email).ToHash()
		_, err := authHandler.InsertClient(ctx, fname, lname, email, passHash, source, profilePic)
		if err != nil {
			logger.Error(ctx, "Account already exists", err)
			return nil, errorHandler.ErrRecExists
		}
		clientRec, err = authHandler.CheckAccountForLogin(ctx, email)
	}

	token, err := authUtils.CreateLoginToken(clientRec)
	if err != nil {
		logger.Error(ctx, "Error in creating token", err)
		return nil, errorHandler.ErrNoData
	}

	var response = make(map[string]interface{})
	response["token"] = token
	response["fname"] = clientRec["fname"]
	response["lname"] = clientRec["lname"]
	response["ip"] = clientRec["ip"]
	response["device"] = clientRec["device"]
	response["email"] = clientRec["email"]
	response["pro_img"] = clientRec["pro_img"]

	return response, nil
}
