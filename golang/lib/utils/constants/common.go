package constants

var ClientRecordCollectionName = "client_rec"

var (
	SORT        = "sort"
	SORT_BY     = "sort_by"
	SEARCH_BY   = "search_by"
	SEARCH_TEXT = "search_text"
	PAGE_NUMBER = "page"
	PER_PAGE    = "per_page"
)

var (
	FORM_DATA_NAME                  = "name"
	FORM_DATA_IMAGE                 = "image"
	FORM_DATA_DATA                  = "data"
	FORM_DATA_CATEGORY              = "category"
	FORM_DATA_ID                    = "id"
	FORM_DATA_PREVIEW               = "preview"
	FORM_DATA_TYPE                  = "type"
	FORM_DATA_DESCRIPTION           = "description"
	FORM_DATA_PARENT_ID             = "parent_id"
	FORM_DATA_THUMBNAIL             = "thumbnail"
	FORM_DATA_FILE                  = "file"
	FORM_DATA_FILE_TYPE             = "file_type"
	FORM_DATA_DOCUMENT_CATEGORY     = "document_category"
	FORM_DATA_DELETE_STATUS         = "delete_status"
	FORM_DATA_TAGS                  = "tags"
	FORM_DATA_SOURCE_PARENT_ID      = "source_parent_id"
	FORM_DATA_DESTINATION_PARENT_ID = "destination_parent_id"
	FORM_DATA_URL                   = "url"
	FORM_DATA_FILE_SIZE             = "file_size"
	FORM_DATA_SIZE                  = "size"
)

var (
	CLIENT_ID       = "client_id"
	SUB_ACCOUNT_ID  = "sub_account_id"
	UPDATED_BY      = "updated_by"
	UPDATED_BY_TYPE = "updated_by_type"
	UPDATED_BY_ID   = "updated_by_id"
)

var (
	FORM_DATA_FNAME               = "fname"
	FORM_DATA_LNAME               = "lname"
	FORM_DATA_EMAIL               = "email"
	FORM_DATA_PHONE               = "phone"
	FORM_DATA_IP                  = "ip"
	FORM_DATA_DEVICE              = "device"
	FORM_DATA_PROFILE_IMAGE       = "pro_img"
	FORM_DATA_COMPANY_INFORMATION = "company_info"
	FORM_DATA_ADDRESS             = "address"
	FORM_DATA_INDUSTRY            = "industry"
	FORM_DATA_PASSWORD_HASH       = "pass_hash"
	FORM_DATA_STATUS              = "status"
	FORM_DATA_PASSWORD            = "password"
	FORM_DATA_OTP                 = "otp"
	FORM_DATA_VERIFICATION        = "verification"
	FORM_DATA_VERIFIED_ON         = "verified_on"
	FORM_DATA_NEW_EMAIL           = "new_email"
)

var VERIFICATION_INFO = "verification_info"

var (
	FORM_DATA_COMPANY_NAME    = "company_name"
	FORM_DATA_COMPANY_WEBSITE = "company_website"
)

var (
	STATUS_ACTIVE   = "A"
	STATUS_IN_TRASH = "D"
	STATUS_PAUSE    = "P"
)

var (
	STATUS_VERIFICATION_PENDING = "P"
	STATUS_VERIFIED             = "V"
)

var OTP_SIZE = 6
var OTP_TIMEOUT = 5 * 60 // OTP validty is 5 minutes

var (
	CATEGORY_EMAIL = "email"
	CATEGORY_SMS   = "sms"
)

var (
	VERIFICATION_STATUS_PENDING      = "pending"
	VERIFICATION_STATUS_VERIFIED     = "verified"
	VERIFICATION_STATUS_NOT_VERIFIED = "not-verified"
)
