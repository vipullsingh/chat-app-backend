package s3Wrapper

import (
	serverconfig "chatapp/config/serverConfig"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func initiateS3Client() (*s3.Client, error) {

	configure, err := config.LoadDefaultConfig(
		context.Background(),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(serverconfig.S3_AMAZON_CONFIG_KEY, serverconfig.S3_AMAZON_CONFIG_SECRET_KEY, "")),
		config.WithRegion(serverconfig.S3_AMAZON_CONFIG_REGION),
	)

	if err != nil {
		return nil, err
	}

	s3Client := s3.NewFromConfig(configure)

	return s3Client, nil
}

func PutFileObject(filename string, file io.Reader) (*s3.PutObjectOutput, error) {

	s3Client, err := initiateS3Client()

	if err != nil {
		return nil, err
	}

	putObjectInput := &s3.PutObjectInput{
		Bucket: aws.String(serverconfig.S3_AMAZON_CONFIG_BUCKET_NAME),
		Key:    aws.String(filename),
		Body:   file,
	}

	response, err := s3Client.PutObject(context.Background(), putObjectInput)

	if err != nil {
		return nil, err
	}

	return response, nil
}

func GetFileObject(fileName string) ([]byte, error) {

	s3Client, err := initiateS3Client()
	if err != nil {
		return nil, err
	}

	result, err := s3Client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(serverconfig.S3_AMAZON_CONFIG_BUCKET_NAME),
		Key:    aws.String(fileName),
	})

	if err != nil {
		return nil, err
	}
	defer result.Body.Close()

	body, err := io.ReadAll(result.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}

func DeleteFileObject(fileName string) (*s3.DeleteObjectOutput, error) {
	s3Client, err := initiateS3Client()

	if err != nil {
		return nil, err
	}

	deleteObjectInput := &s3.DeleteObjectInput{
		Bucket: aws.String(serverconfig.S3_AMAZON_CONFIG_BUCKET_NAME),
		Key:    aws.String(fileName),
	}

	response, err := s3Client.DeleteObject(context.Background(), deleteObjectInput)

	if err != nil {
		return nil, err
	}

	return response, nil
}

func GetFromS3(fileName string, w http.ResponseWriter, r *http.Request) {
	s3Client, err := initiateS3Client()
	if err != nil {

	}

	result, err := s3Client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(serverconfig.S3_AMAZON_CONFIG_BUCKET_NAME),
		Key:    aws.String(fileName),
	})

	if err != nil {

	}
	defer result.Body.Close()

	body, err := io.ReadAll(result.Body)
	if err != nil {

	}

	downloadFile(body, w, r)

}

func downloadFile(content []byte, w http.ResponseWriter, r *http.Request) {
	tempFile, err := os.CreateTemp("", "download-*.png")
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create temporary file: %v", err), http.StatusInternalServerError)
		return
	}
	defer os.Remove(tempFile.Name()) // Clean up the file after use

	_, err = tempFile.Write(content)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to write to temporary file: %v", err), http.StatusInternalServerError)
		return
	}

	fileType := "image/png"

	w.Header().Set("Content-Disposition", "attachment; filename=\""+filepath.Base(tempFile.Name())+"\"")
	w.Header().Set("Content-Type", fileType)

	tempFile.Seek(0, 0) // Go to the beginning of the file

	http.ServeFile(w, r, tempFile.Name())
}
