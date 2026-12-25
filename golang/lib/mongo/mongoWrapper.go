package mongoWrapper

import (
	serverconfig "chatapp/config/serverConfig"
	"chatapp/lib/logger"
	"context"
	"log"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type MongoHandler interface {
	StartSession() (mongo.Session, error)
	Insert(collection string, document interface{}, opts ...*options.InsertOneOptions) (*mongo.InsertOneResult, error)
	UpdateOne(collection string, filter interface{}, update interface{}, opts ...*options.UpdateOptions) (*mongo.UpdateResult, error)
	UpdateMany(collection string, filter interface{}, update interface{}, opts ...*options.UpdateOptions) (*mongo.UpdateResult, error)
	BulkWrite(ctx context.Context, collection string, models []mongo.WriteModel, opts ...*options.BulkWriteOptions) (*mongo.BulkWriteResult, error)
	Find(collection string, filter interface{}, opts *options.FindOptions) (results []bson.M, err error)
	FindOne(collection string, filter interface{}, opts *options.FindOneOptions) (result bson.M, err error)
	Count(collection string, filter interface{}) (result int64, err error)
	Delete(collectionName string, filter interface{}, opts *options.DeleteOptions, deleteMany bool) (*mongo.DeleteResult, error)
	GetMongoID(id string) (primitive.ObjectID, error)
}

type MongoHandlerImpl struct{}

func NewMongoHandler() *MongoHandlerImpl {
	return &MongoHandlerImpl{}
}

// const DB = "fwdb"

// InitiateMongoClient : intialize a connection with mongodb
func initiateMongoClient(readPreference string) *mongo.Client {
	var err error
	var client *mongo.Client

	credential := options.Credential{
		Username: serverconfig.DB_USERNAME,
		Password: serverconfig.DB_PASSWORD,
	}

	opts := options.Client()

	if readPreference == "s" {
		opts.SetReadPreference(readpref.Secondary())
	}

	opts.ApplyURI(serverconfig.DB_HOST).SetAuth(credential)
	opts.SetMaxPoolSize(uint64(serverconfig.DB_MAX_POOLSIZE))

	//Connect will set the info in Client struct and start goRoutine (there is no I/O yet, use Ping to do I/O to test actual connection)
	if client, err = mongo.Connect(context.Background(), opts); err != nil {
		log.Println(err.Error())
		//TODO:: Need to send the error to an error logger for DB with strack trace
		//this will help us recognize any logical issue with the DB indexes or business logic
	}
	return client
}

// Insert: inserts one document passed to it
// overwrites the create_time and update_time fields
func (m *MongoHandlerImpl) Insert(collection string, document interface{}, opts ...*options.InsertOneOptions) (*mongo.InsertOneResult, error) {

	//insert create and update time for document
	/*
		document := make(map[string]interface{})
		document["event_map_id"] = mapEventMongoID
		document["name"] = eventName
		// document["create_time"] = time.Now()
		// document["update_time"] = time.Now()

		// document.create_time = time.Now()

		// document = append(document, bson.D{"id": k, "v": v})
	*/
	log.Printf("Type ot document to insert : %T", document)

	v, _ := document.(map[string]interface{})
	v["create_time"] = time.Now()
	v["update_time"] = time.Now()
	document = v

	//document["create_time"] = time.Now()
	// document["update_time"] = time.Now()

	//ge the collection from database
	coll := GetDBConnection().Collection(collection)

	// fmt.Println(document)
	//insert the provided document with options
	insertResult, err := coll.InsertOne(context.TODO(), document, opts...)

	// fmt.Println(insertResult)
	if err != nil {
		log.Println(err)
		//TODO:: Need to send the error to an error logger for DB with strack trace
		//this will help us recognize any logical issue with the DB indexes or business logic
		return nil, err
	}

	return insertResult, nil
}

// Insert : inserts a no. of documents passed to it
func InsertMany(collection string, document []interface{}, opts ...*options.InsertManyOptions) (*mongo.InsertManyResult, error) {

	//insert create and update time for document
	// document["create_time"] = time.Now()
	// document["update_time"] = time.Now()

	// document.create_time = time.Now()

	// document = append(document, bson.D{"id": k, "v": v})
	log.Printf("Type ot document to insert : %T", document)

	//ge the collection from database
	coll := GetDBConnection().Collection(collection)

	//insert the provided document with options
	insertResult, err := coll.InsertMany(context.TODO(), document, opts...)

	if err != nil {
		log.Println(err)
		//TODO:: Need to send the error to an error logger for DB with strack trace
		//this will help us recognize any logical issue with the DB indexes or business logic
	}

	return insertResult, err
}

func (m *MongoHandlerImpl) UpdateOne(collection string, filter interface{}, update interface{}, opts ...*options.UpdateOptions) (*mongo.UpdateResult, error) {
	coll := GetDBConnection().Collection(collection)

	// TODO : Need to update_time

	updateResult, err := coll.UpdateOne(context.TODO(), filter, update)

	if err != nil {
		log.Println(err)
	}

	return updateResult, err
}

func (m *MongoHandlerImpl) StartSession() (mongo.Session, error) {
	client := getClientPool()
	session, err := client.StartSession()
	if err != nil {
		return nil, err
	}
	return session, nil
}

func (m *MongoHandlerImpl) BulkWrite(ctx context.Context, collection string, models []mongo.WriteModel, opts ...*options.BulkWriteOptions) (*mongo.BulkWriteResult, error) {
	coll := GetDBConnection().Collection(collection)

	bulkWriteResult, err := coll.BulkWrite(ctx, models, opts...)
	if err != nil {
		logger.Info(ctx, "Error in Bulk Write Operation : "+err.Error())
	}

	return bulkWriteResult, err
}

func (m *MongoHandlerImpl) UpdateMany(collection string, filter interface{}, update interface{}, opts ...*options.UpdateOptions) (*mongo.UpdateResult, error) {
	coll := GetDBConnection().Collection(collection)

	updateResult, err := coll.UpdateMany(context.TODO(), filter, update)

	if err != nil {
		log.Println(err)
	}

	return updateResult, err
}

type findResult interface{}

// Find : fetches the documents from mongo based on provided filters, limit and offset
func (m *MongoHandlerImpl) Find(collection string, filter interface{},
	opts *options.FindOptions) (results []bson.M, err error) {
	coll := GetDBConnection().Collection(collection)

	//insert the provided document with options
	cursor, err := coll.Find(context.TODO(), filter, opts)

	if err != nil {
		log.Println(err)
		return nil, err
		//TODO:: Need to send the error to an error logger for DB with strack trace
		//this will help us recognize any logical issue with the DB indexes or business logic
	}

	if err = cursor.All(context.TODO(), &results); err != nil {
		log.Fatal(err)
		return nil, err
	}

	return results, nil

}

func (m *MongoHandlerImpl) FindOne(collection string, filter interface{},
	opts *options.FindOneOptions) (result bson.M, err error) {
	coll := GetDBConnection().Collection(collection)

	//insert the provided document with options
	rec := coll.FindOne(context.TODO(), filter, opts)

	err = rec.Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return result, err
		}
		return result, err
	}

	return result, err

}

func (m *MongoHandlerImpl) Count(collection string, filter interface{}) (result int64, err error) {
	coll := GetDBConnection().Collection(collection)

	count, err := coll.CountDocuments(context.TODO(), filter)

	if err != nil {
		return 0, err
	}
	return count, nil
}

func (m *MongoHandlerImpl) Delete(collectionName string, filter interface{},
	opts *options.DeleteOptions, deleteMany bool) (*mongo.DeleteResult, error) {

	log.Println("Delete Document worked properly...")

	collection := GetDBConnection().Collection(collectionName)

	if deleteMany {
		result, err := collection.DeleteOne(context.TODO(), filter, opts)

		if err != nil {
			return result, err
		}

		return result, err
	}

	result, err := collection.DeleteMany(context.TODO(), filter, opts)

	if err != nil {
		return result, err
	}

	return result, err

}

// GetMongoID : converts the mongod objectID from string to ObjectID
func (m *MongoHandlerImpl) GetMongoID(id string) (primitive.ObjectID, error) {

	oId, err := primitive.ObjectIDFromHex(id)

	// if err != nil {
	// 	return oId
	// }
	// fmt.Printf("%s %v %T", err, oId, oId)
	return oId, err
}

// GetNewMongoID : returns a new mongo _id
func GetNewMongoID() primitive.ObjectID {
	return primitive.NewObjectID()
}

// GetStringOfMongoID : converts mongo ObjectID to string
func GetStringOfMongoID(obejctId interface{}) string {
	stringId := obejctId.(primitive.ObjectID).Hex()
	return stringId
}

var mongoClientPoolReadPref *mongo.Client
var mongoClientPool *mongo.Client
var mongoDatabases map[string]*mongo.Database

var dbLock = &sync.Mutex{}
var connLock = &sync.Mutex{}

func GetDBConnection(dbNameOpt ...string) *mongo.Database { //assuming there will be only one DB
	/***
		Database() call just sets the Client info plus extra info in Database struct (no connection is made)
		when you actually run a query at that time actual connection is used from Client->sessions and
		used to carry out I/O so it is safe to use this multiple times in concorrent goroutines
	***/
	var dbNameStr string
	readPref := false
	if len(dbNameOpt) > 0 {
		dbNameStr = dbNameOpt[0]
	} else {
		dbNameStr = serverconfig.DEFAULT_DB_NAME
		//TODO:: DBs_INFO[DEFAULT_DB_NAME] = map[string]interface{}{

	}

	//TODO:: if dbNameStr starts with R- readPref  true
	// dbNameStr = substr(2, readPref)
	if len(mongoDatabases) == 0 {
		mongoDatabases = make(map[string]*mongo.Database)
	}
	if mongoDatabases[dbNameStr] == nil {
		dbLock.Lock()
		defer dbLock.Unlock()
		if mongoDatabases[dbNameStr] == nil { //chances are extremely low but this is fail proof
			mongoClient := getClientPool(readPref)

			mongoDatabases[dbNameStr] = mongoClient.Database(dbNameStr)
		}
	}

	return mongoDatabases[dbNameStr]
}

func getClientPool(readPrefOpt ...bool) *mongo.Client {
	/***
		initiateMongoClient() call will set the Client struct with info and start the monitoring goroutine
		no actual I/O or network conenction is made, use Ping to test connection
	***/
	readPref := true

	if len(readPrefOpt) > 0 {
		readPref = readPrefOpt[0]
	}

	if readPref {
		if mongoClientPoolReadPref == nil {
			connLock.Lock()
			defer connLock.Unlock()
			if mongoClientPoolReadPref == nil {
				mongoClientPoolReadPref = initiateMongoClient("s")
			}
		}
	} else {
		if mongoClientPool == nil {
			connLock.Lock()
			defer connLock.Unlock()
			if mongoClientPool == nil {
				mongoClientPool = initiateMongoClient("")
			}
		}
	}
	return mongoClientPool
}
