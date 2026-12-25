package constants

var (
	FolderDocumentType = "folder"
)

var (
	FileManagerCollectionName = "files_record"
	FileDocumentType          = "file"
	BaseUrl                   = "https://vibify.s3.amazonaws.com/"
)

var (
	DELETE_STATUS_ACTIVE   = "A"
	DELETE_STATUS_IN_TRASH = "D"
)

const (
	THUMBNAIL_SIZE uint = 100
	ORIGINAL_SIZE  uint = 0
	MEDIUM_SIZE    uint = 400
)

const (
	THUMBNAIL_TEXT = "thumbnail"
	ORIGINAL_TEXT  = "original"
	MEDIUM_TEXT    = "medium"
	VIDEO_TEXT     = "video"
)

var ASSETS_DIRECTORY_PATH = "assets/"
var IMAGES_DIRECTORY_PATH = "images/"
var VIDEOS_DIRECTORY_PATH = "videos/"
var DOCUMENTS_IN_FOLDER = "documents"
var ITEM_COUNT = "item_count"

var FILE_MANAGER_DOCUMENT_ACTION_MOVE_TO_TRASH = "moveToTrash"
var FILE_MANAGER_DOCUMENT_ACTION_RESTORE_FROM_TRASH = "restore"

var Max_FILE_SIZE = int64(2 * 1024 * 1024) // 2MB in bytes
