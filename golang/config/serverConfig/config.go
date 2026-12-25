package serverconfig

import "chatapp/config/env"

var API_PORT = "0103"
var API_BASE_PATH = "/v1"
var SecretKey = []byte(env.MustGet("JWT_SECRET"))

var DB_HOST = "mongodb://localhost:27017"
var DB_PORT = "27017"
var DB_USERNAME = "chatappuser"
var DB_PASSWORD = env.Get("DB_PASSWORD", "")
var DEFAULT_DB_NAME = "chatappdb"
var DB_MAX_POOLSIZE = 100

var DBs_INFO = map[string]interface{}{
	DEFAULT_DB_NAME: map[string]interface{}{
		"username": DB_USERNAME,
		"password": DB_PASSWORD,
		"poolsize": DB_MAX_POOLSIZE},
}

var S3_AMAZON_CONFIG_KEY = env.Get("S3_AMAZON_CONFIG_KEY", "")
var S3_AMAZON_CONFIG_SECRET_KEY = env.Get("S3_AMAZON_CONFIG_SECRET_KEY", "")
var S3_AMAZON_CONFIG_BUCKET_NAME = "cha"
var S3_AMAZON_CONFIG_REGION = "us-east-1"
