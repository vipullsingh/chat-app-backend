package authService

import (
	"chatapp/config/model"
	"chatapp/lib/logger"
	mongoWrapper "chatapp/lib/mongo"
	"chatapp/lib/utils/constants"
	errorHandler "chatapp/lib/utils/responseWriter/error"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	ClientRec = "client_rec"
)

type AuthHandler interface {
	CheckIfAccountExists(ctx context.Context, email model.Email) (bool, error)
	CheckAccountForLogin(ctx context.Context, email model.Email) (record map[string]interface{}, err error)
	InsertClient(ctx context.Context, fname string, lname string, email model.Email, hashedPassword string, source string, profilePic string) (string, error)
}

func NewAuthHandler() AuthHandler {
	return &AuthHandlerImpl{}
}

type AuthHandlerImpl struct{}

// CheckAccountForLogin implements AuthHelper.
func (a *AuthHandlerImpl) CheckAccountForLogin(ctx context.Context, email model.Email) (record map[string]interface{}, err error) {
	filter := bson.D{{Key: "email", Value: email.String()}}

	project := bson.D{
		{Key: "email", Value: 1},
		{Key: "pass_hash", Value: 1},
		{Key: "_id", Value: 1},
		{Key: "fname", Value: 1},
		{Key: "lname", Value: 1},
		{Key: "ip", Value: 1},
		{Key: "device", Value: 1},
		{Key: "pro_img", Value: 1},
	}
	opts := options.FindOne().SetProjection(project)

	mongoHandler := mongoWrapper.NewMongoHandler()
	result, err := mongoHandler.FindOne(ClientRec, filter, opts)

	if err != nil {
		logger.Error(ctx, "Account not found", err)
		return nil, err
	}

	return result, err

}

// CheckIfAccountExists implements AuthHelper.
func (a *AuthHandlerImpl) CheckIfAccountExists(ctx context.Context, email model.Email) (exists bool, err error) {
	filter := bson.D{{Key: "email", Value: email.String()}}

	opts := options.FindOne()

	mongoHandler := mongoWrapper.NewMongoHandler()

	clientRec, err := mongoHandler.FindOne(ClientRec, filter, opts)

	if err != nil {
		// check if error is Not found in database
		logger.Error(ctx, "Error occured", err)
		if err == mongo.ErrNoDocuments {
			return false, nil
		}
		return true, err
	}

	if len(clientRec) > 0 {
		logger.Error(ctx, "Account already exists with email address", errorHandler.ErrRecExists)
		return true, errorHandler.ErrRecExists
	}

	return false, nil
}

// InsertClient implements AuthHelper.
func (a *AuthHandlerImpl) InsertClient(ctx context.Context, fname string, lname string, email model.Email, hashedPassword string, source string, profilePic string) (clientID string, err error) {
	document := make(map[string]interface{})

	document["fname"] = fname
	document["lname"] = lname
	document["email"] = email.String()
	document["pass_hash"] = hashedPassword
	document["ip"] = ctx.Value("ip")
	document["device"] = ctx.Value("device")
	document["pro_img"] = profilePic
	document[constants.FORM_DATA_STATUS] = constants.STATUS_ACTIVE

	notificationAlerts := make(map[string]interface{})

	notificationAlerts[constants.NOTIFICATION_ALERT_PRODUCT_INFO_AND_UPDATES] = true
	notificationAlerts[constants.NOTIFICATION_ALERT_OFFERS_AND_PROMOTIONS] = true
	notificationAlerts[constants.NOTIFICATION_ALERT_NEWSLETTERS_AND_MARKETING_RESOURCES] = true
	notificationAlerts[constants.NOTIFICATION_ALERT_FEEDBACK_AND_SURVEYS] = true
	notificationAlerts[constants.NOTIFICATION_ALERT_ACCOUNT_ASSISTANCE_AND_HELPFUL_TIPS] = true
	notificationAlerts[constants.NOTIFICATION_ALERT_OPT_OUT_OF_ALL_COMMUNICATION] = true

	// adding notification alerts
	document[constants.FORM_DATA_NOTIFICATION_ALERTS] = notificationAlerts

	if source == "" {
		document["source"] = source
	}

	//TODO:: add other parameters

	opts := options.InsertOne()

	mongoHandler := mongoWrapper.NewMongoHandler()
	insertResult, err := mongoHandler.Insert(ClientRec, document, opts)

	if err != nil {
		logger.Error(ctx, "Error occured", err)
		return clientID, err
	}

	if _id, ok := insertResult.InsertedID.(primitive.ObjectID); ok {
		clientID = model.MongoID(_id.Hex()).String()
	}

	return clientID, nil
}
