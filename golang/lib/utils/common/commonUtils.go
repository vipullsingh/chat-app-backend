package commonUtils

import (
	"bytes"
	serverconfig "chatapp/config/serverConfig"
	"chatapp/lib/logger"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"io/fs"
	"log"
	"math"
	"net/http"
	"os"
	"os/exec"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/nfnt/resize"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	//"github.com/davidbyttow/govips/v2/vips"
	//"github.com/llgcode/draw2d/draw2dimg"
	//"github.com/rogpeppe/misc/svg"
)

func GetFloatVal(strVal string, defaultVal float64) float64 {
	val, err := strconv.ParseFloat(strings.TrimSpace(strVal), 64)
	if err == nil && val != math.NaN() && val != math.Inf(-1) && val != math.Inf(1) {
		return val
	}
	return defaultVal
}

func GetIntVal(strVal string, defaultVal int) int {
	val, err := strconv.ParseInt(strings.TrimSpace(strVal), 10, 64)
	if err == nil {
		return int(val)
	}
	return defaultVal
}

func GetBoolVal(strVal string, defaultVal bool) bool {
	val, err := strconv.ParseBool(strings.TrimSpace(strVal))
	if err == nil {
		return val
	}
	return defaultVal
}

// converts rgba or rgb to html/css hex
func CheckAndConvertToHexColor(colorOrig string) string {
	if strings.HasPrefix(colorOrig, "r") || strings.HasPrefix(colorOrig, "R") { // just to optimize as most of the strings will be without rgba
		colorStr := strings.ToLower(colorOrig)
		if strings.HasPrefix(colorStr, "rgb") {
			//format would be rgba(250,250,252,0.7) or rgb(250,250,252)
			re := regexp.MustCompile(`\s*rgba\s*\(|\s*rgb\s*\(|\)|\,`)
			colorStr = re.ReplaceAllString(colorStr, " ")
			vals := strings.Fields(colorStr)
			r := int64(255)
			g := int64(255)
			b := int64(255)
			a := 1.0
			var err error
			if len(vals) >= 3 {
				r, err = strconv.ParseInt(vals[0], 10, 64)
				if err != nil || r > 255 {
					r = 255
				}
				g, err = strconv.ParseInt(vals[1], 10, 64)
				if err != nil || g > 255 {
					g = 255
				}
				b, err = strconv.ParseInt(vals[2], 10, 64)
				if err != nil || b > 255 {
					b = 255
				}
				if len(vals) > 3 {
					a, err = strconv.ParseFloat(vals[3], 64)
					if err != nil || a > 1.0 {
						a = 1.0
					}
				}

				return fmt.Sprintf("#%02x%02x%02x%02x", r, g, b, int64(a*255.0))
			}

		}
	}
	return colorOrig
}

var _cacheDir = "cache"
var _ywDirCreated = map[int]bool{}

func FetchUrlDataBytes(url string, useCache bool) []byte {
	var bodyData []byte

	filePath := ""
	if useCache {
		tn := time.Now()
		yr, week := tn.ISOWeek()
		yw := yr*100 + week
		dirPath := fmt.Sprintf(`%s/%v`, _cacheDir, yw)
		if !_ywDirCreated[yw] {
			if ok := os.Mkdir(dirPath, 0700); ok == nil {
				_ywDirCreated[yw] = true
			}
		}
		re := regexp.MustCompile(`[^a-zA-Z0-9]+`)
		urlId := re.ReplaceAllString(url, "_")
		filePath = fmt.Sprintf(`%s/%s.cache`, dirPath, urlId)
		fileData, err := CheckAndGetFileDataBytes(filePath)
		if err == nil && len(fileData) > 10 {
			return fileData
		}
	}

	var client http.Client
	resp, err := client.Get(url)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			bodyBytes, err := io.ReadAll(resp.Body)
			// if u want to read the body many time
			// u need to restore
			// reader := io.NopCloser(bytes.NewReader(bodyBytes))
			if err == nil {
				if useCache {
					CheckAndWriteFileDataBytes(filePath, bodyBytes, 0600)
				}
				return bodyBytes
			}
		}
	}
	return bodyData
}

func CheckAndGetFileDataBytes(fileName string) ([]byte, error) {
	return os.ReadFile(fileName)
}

func CheckAndWriteFileDataBytes(fileName string, data []byte, perm fs.FileMode) error {
	return os.WriteFile(fileName, data, perm)
}

func GetReqDataAny(req *http.Request, key string) string {
	val := req.Header.Get(key)
	if val == "" {
		c, err := req.Cookie(key)
		if err == nil && c.Valid() == nil {
			val = c.Value
		} else {
			val = req.FormValue(key)
		}
	}
	return val
}

// will try to get key value from POST, PUT or GET in the same order
func GetReqDataForm(req *http.Request, key string) string {
	return req.FormValue(key)
}

func GetMD5Hash(str string) string {
	hash := md5.New()
	hash.Write([]byte(str))
	return hex.EncodeToString(hash.Sum(nil))
}

func SetContext(ctx context.Context, key string, value any) context.Context {
	return context.WithValue(ctx, key, value)
}

func GetContext(ctx context.Context, key string) any {
	return ctx.Value(key)
}

func GetAuthKey() string {
	return string(serverconfig.SecretKey)
}

func GetPrefixStr(ctx context.Context) string {
	prefixStr := "qr-LOCAL-"
	prefixStrA := GetContext(ctx, "PROJECT_PREFIX") //qr-
	if prefixStrA != nil {
		prefixStr = prefixStrA.(string)
	}

	pfix := GetContext(ctx, "PREFIX") //DEV STAG L ""
	if pfix != nil {
		prefixStr += pfix.(string)
	}
	return prefixStr
}

func ObjectIDFromHex(s string) (_id primitive.ObjectID, err error) {
	_id, err = primitive.ObjectIDFromHex(s)
	if err != nil {
		fmt.Println(err)
		return _id, err
	}
	return _id, nil
}

func ConvertInterfaceToBson(rec interface{}) (convertedBson bson.M) {
	b, err := json.Marshal(rec)
	if err != nil {
		return
	}
	json.Unmarshal(b, &convertedBson)
	return
}

func ConvertStructToMap(obj interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	objValue := reflect.ValueOf(obj)

	// Ensure obj is a struct
	if objValue.Kind() != reflect.Struct {
		return result
	}

	objType := objValue.Type()
	for i := 0; i < objValue.NumField(); i++ {
		field := objType.Field(i)
		result[field.Name] = objValue.Field(i).Interface()
	}
	return result
}

func GetValueFromBsonM(doc bson.M, keyName string, expectedType interface{}) (interface{}, error) {
	// Check if the key exists in the bson.M
	val, exists := doc[keyName]
	if !exists {
		return nil, fmt.Errorf("key %s not found", keyName)
	}

	// Perform type assertion based on the expected type
	switch v := val.(type) {
	case string:
		_, ok := expectedType.(string)
		if ok {
			return v, nil
		}
	case int32:
		if _, ok := expectedType.(int32); ok {
			return v, nil
		}
	case bool:
		if _, ok := expectedType.(bool); ok {
			return v, nil
		}
	case float64:
		if _, ok := expectedType.(float64); ok {
			return v, nil
		}
	case []string:
		if _, ok := expectedType.([]string); ok {
			return v, nil
		}
	case bson.A:
		if _, ok := expectedType.(bson.A); ok {
			return v, nil
		}
	case map[string]interface{}:
		if _, ok := expectedType.(map[string]interface{}); ok {
			return v, nil
		}
	default:
		return nil, fmt.Errorf("unsupported type")
	}
	return nil, fmt.Errorf("type mismatch: expected %T but got %T", expectedType, val)
}

func GetStringArrayFromBsonM(doc bson.M, keyName string) (result []string, err error) {

	result = make([]string, 0)
	children, ok := doc[keyName].(bson.A)

	if !ok {
		return result, errors.New("Data with given key " + keyName + "is not present")
	}

	for i, item := range children {
		if str, ok := item.(string); ok {
			result = append(result, str)
		} else {
			return make([]string, 0), errors.New("non string item found at index " + fmt.Sprint(i))
		}
	}
	return result, err
}

func GenerateUniqueFileDirName() string {
	return uuid.New().String()
}

func DownloadVideoFromYoutube(url string, videoFileName string, start string, duration string) error {
	cmd := exec.Command("yt-dlp", "-f", "bestvideo[ext=mp4]", "--output", videoFileName, url)
	return cmd.Run()
}

func ConvertVideoToGif(inputVideo string, outputGif string, start string, duration string) error {
	cmd := exec.Command("ffmpeg", "-ss", start, "-t", duration, "-i", inputVideo, "-vf", "fps=60,scale=320:-1:flags=lanczos", "-c:v", "gif", outputGif)
	return cmd.Run()
}

func ConvertArrayStringToArrayOfString(arrayString string) ([]string, error) {
	var result []string

	err := json.Unmarshal([]byte(arrayString), &result)
	if err != nil {
		return result, err
	}
	return result, nil
}

func ParseJSON(jsonData string, v interface{}) error {
	err := json.Unmarshal([]byte(jsonData), v)
	if err != nil {
		return err
	}
	return nil
}

// Function which takes multiple strings and joined them with `.`
func JoinStringsWithDot(args ...string) string {
	return strings.Join(args, ".")
}

func ResizeAndEncodeImageIntoPng(image image.Image, size uint) (*bytes.Reader, error) {

	if size != 0 {
		image = resize.Resize(size, size, image, resize.Lanczos3)
	}

	var buffer bytes.Buffer
	err := png.Encode(&buffer, image)

	if err != nil {
		logger.Error(context.Background(), "Error in endocing image to PNG : ", err)
		return nil, err
	}

	return bytes.NewReader(buffer.Bytes()), nil
}

func ResizeAndEncodeImage(image image.Image, size uint, format string) (*bytes.Reader, error) {

	if size != 0 {
		image = resize.Resize(size, size, image, resize.Lanczos3)
	}

	var buffer bytes.Buffer
	var err error

	switch format {
	case ".jpeg":
		err = jpeg.Encode(&buffer, image, nil)
	case ".jpg":
		err = jpeg.Encode(&buffer, image, nil)
	case ".gif":
		err = gif.Encode(&buffer, image, nil)
	case ".png":
		err = png.Encode(&buffer, image)
	default:
		err = fmt.Errorf("unsupported format: %s", format)
	}

	if err != nil {
		log.Println("Error encoding image to", format, ":", err)
		return nil, err
	}

	return bytes.NewReader(buffer.Bytes()), nil
}
