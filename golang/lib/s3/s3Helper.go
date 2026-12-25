package s3Wrapper

import (
	"bytes"
	"chatapp/lib/logger"
	commonUtils "chatapp/lib/utils/common"
	fileManagerConstants "chatapp/lib/utils/constants"
	"context"
	"fmt"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/nfnt/resize"
)

func generateUniqueFileDirName() string {
	return uuid.New().String()
}

type S3FileHandler interface {
	InsertFileInS3(fileNamePrefix string, file multipart.File, fileType string, fileExtension string, thumbnail multipart.File) (map[string]interface{}, error)
	InsertImageFileInS3(filename string, file multipart.File, fileExtension string) (response map[string]interface{}, err error)
	InsertVideoFileInS3(filename string, videoFile multipart.File, thumbnail multipart.File) (response bool, err error)
	InsertOtherTypesFileInS3(filename string, file multipart.File) (response bool, err error)

	// Used for JSON and HTML code only
	InsertAnyTypeFileInS3(filename string, htmlContent string) error

	UpdateDataInS3(filename string, updatedData io.Reader) error

	GetFileFromS3(fileName string) ([]byte, error)
}

type S3FileHandlerImpl struct{}

func NewS3FileHandler() *S3FileHandlerImpl {
	return &S3FileHandlerImpl{}
}

// Used for JSON and HTML code
func (f *S3FileHandlerImpl) InsertAnyTypeFileInS3(filename string, htmlContent string) error {

	_, err := PutFileObject(filename, bytes.NewReader([]byte(htmlContent)))

	if err != nil {
		logger.Error(context.Background(), "Error in inserting file in S3 Amazon : ", err)
		return err
	}

	return nil
}

func (f *S3FileHandlerImpl) InsertFileInS3(filePath string, file multipart.File, fileType string, fileExtension string,
	thumbnail multipart.File) (response map[string]interface{}, err error) {

	response = make(map[string]interface{})

	var result bool

	directoryName := filePath

	fmt.Println("fileType: "+fileType+" : ", strings.HasPrefix(fileType, "image"))

	switch {
	case strings.HasPrefix(fileType, "image"):

		response, err = f.InsertImageFileInS3(directoryName, file, fileExtension)
		if err != nil {
			logger.Error(context.Background(), "Error in inserting image file in S3 Amazon : ", err)
			return nil, err
		}

	case strings.HasPrefix(fileType, "video"):

		_, err = f.InsertVideoFileInS3(directoryName, file, thumbnail)

		if err != nil || !result {
			logger.Error(context.Background(), "Error in inserting video file in S3 Amazon : ", err)
			return nil, err
		}

		response[fileManagerConstants.THUMBNAIL_TEXT] = directoryName + "/" + fileManagerConstants.THUMBNAIL_TEXT
		response[fileManagerConstants.VIDEO_TEXT] = directoryName + "/" + fileManagerConstants.VIDEO_TEXT

	default:

		_, err = f.InsertOtherTypesFileInS3(directoryName, file)
		if err != nil {
			logger.Error(context.Background(), "Error in inserting file in S3 Amazon : ", err)
			return nil, err
		}

		response[fileManagerConstants.ORIGINAL_TEXT] = directoryName + "/" + fileManagerConstants.ORIGINAL_TEXT
	}

	if err != nil {
		return nil, err
	}

	return response, nil
}

func (f *S3FileHandlerImpl) InsertImageFileInS3(filename string, file multipart.File, fileExtension string) (response map[string]interface{}, err error) {

	img, _, err := image.Decode(file)

	if err != nil {
		logger.Error(context.Background(), "Error in decoding image : ", err)
		return nil, err
	}

	sizes := []uint{fileManagerConstants.ORIGINAL_SIZE, fileManagerConstants.THUMBNAIL_SIZE, fileManagerConstants.MEDIUM_SIZE}
	var encodedImage []*bytes.Reader

	for i := 0; i < len(sizes); i++ {
		image, err := commonUtils.ResizeAndEncodeImage(img, sizes[i], fileExtension)
		if err != nil {
			return response, err
		}
		encodedImage = append(encodedImage, image)
	}

	var wg sync.WaitGroup
	resultCh := make(chan string, 3) // Buffer size of 3 for 3 goroutines

	wg.Add(3)

	go uploadFilesConcurrently(filename+"/"+fileManagerConstants.ORIGINAL_TEXT+fileExtension, encodedImage[0], &wg, resultCh)
	go uploadFilesConcurrently(filename+"/"+fileManagerConstants.THUMBNAIL_TEXT+fileExtension, encodedImage[1], &wg, resultCh)
	go uploadFilesConcurrently(filename+"/"+fileManagerConstants.MEDIUM_TEXT+fileExtension, encodedImage[2], &wg, resultCh)

	wg.Wait()

	// for i := 0; i < 3; i++ {
	// 	result := <-resultCh
	// 	if result != "" {
	// 		logger.Info(result)
	// 	}
	// }

	close(resultCh)

	response = make(map[string]interface{})
	response[fileManagerConstants.THUMBNAIL_TEXT] = filename + "/" + fileManagerConstants.THUMBNAIL_TEXT + fileExtension
	response[fileManagerConstants.MEDIUM_TEXT] = filename + "/" + fileManagerConstants.MEDIUM_TEXT + fileExtension
	response[fileManagerConstants.ORIGINAL_TEXT] = filename + "/" + fileManagerConstants.ORIGINAL_TEXT + fileExtension

	return response, nil

}

func resizeAndEncodeImageIntoPng(image image.Image, size uint) (*bytes.Reader, error) {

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

func uploadFilesConcurrently(filename string, file io.Reader, wg *sync.WaitGroup, resultCh chan<- string) {
	defer wg.Done()

	response, err := PutFileObject(filename, file)
	if err != nil {
		logger.Error(context.Background(), "Error uploading file in S3 ", err)
		resultCh <- ""
		return
	}

	resultCh <- *response.ETag
}

func (f *S3FileHandlerImpl) InsertVideoFileInS3(filename string, videoFile multipart.File, thumbnail multipart.File) (response bool, err error) {

	// If thumbnail is not provided :
	if thumbnail == nil {

		_, err := PutFileObject(filename+"/"+fileManagerConstants.VIDEO_TEXT, videoFile)
		if err != nil {
			logger.Error(context.Background(), "Error in inserting video file in S3 amazon : ", err)
			return false, err
		}
		return true, nil
	}

	// If thumbnail is provided :
	thumbnailImage, _, err := image.Decode(thumbnail)

	if err != nil {
		logger.Error(context.Background(), "Error in decoding thumbnail image : ", err)
		return false, err
	}

	encodedImage, err := resizeAndEncodeImageIntoPng(thumbnailImage, fileManagerConstants.THUMBNAIL_SIZE)
	if err != nil {
		return false, err
	}

	var wg sync.WaitGroup
	resultCh := make(chan string, 2)

	wg.Add(2)

	go uploadFilesConcurrently(filename+"/"+fileManagerConstants.VIDEO_TEXT, videoFile, &wg, resultCh)
	go uploadFilesConcurrently(filename+"/"+fileManagerConstants.THUMBNAIL_TEXT, encodedImage, &wg, resultCh)

	wg.Wait()

	for i := 0; i < 2; i++ {
		result := <-resultCh
		if result != "" {

		}
	}

	close(resultCh)

	return true, nil
}

func (f *S3FileHandlerImpl) InsertOtherTypesFileInS3(filename string, file multipart.File) (response bool, err error) {
	_, err = PutFileObject(filename, file)

	if err != nil {
		logger.Error(context.Background(), "Error in inserting file in S3 Amazon : ", err)
		return false, err
	}
	return true, nil
}

func (f *S3FileHandlerImpl) UpdateDataInS3(filename string, updatedData io.Reader) error {
	_, err := PutFileObject(filename, updatedData)
	if err != nil {
		logger.Error(context.Background(), "Error in updating file in S3 Amazon : ", err)
		return err
	}

	return nil
}

func (f *S3FileHandlerImpl) GetFileFromS3(fileName string) ([]byte, error) {

	result, err := GetFileObject(fileName)

	if err != nil {
		logger.Error(context.Background(), "Error in getting file from S3 Amazon : ", err)
		return nil, err
	}

	return result, nil
}
