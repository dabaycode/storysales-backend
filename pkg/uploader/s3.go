package uploader

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
)

type Client struct {
	region          string
	bucket          string
	accessKeyID     string
	secretAccessKey string
	session         *session.Session
	uploader        *s3manager.Uploader

	ImageKitURL string
}

type S3Client interface {
	SingleUpload(file model.SingleFile, path string) (string, error)
	SingleUploadByBuf(buf []byte, contentType string) (*s3manager.UploadOutput, error)
	createSession() (*session.Session, error)
	createUploader() *s3manager.Uploader
}

func NewClient(cfg *Config) (*Client, error) {
	imageKitURL := ""
	if cfg.ImageKit.AppID != "" {
		imageKitURL = fmt.Sprintf("ik.imagekit.io/%s", cfg.ImageKit.AppID)
	}
	client := &Client{
		region:          cfg.Region,
		bucket:          cfg.Bucket,
		accessKeyID:     cfg.AccessKeyID,
		secretAccessKey: cfg.SecretAccessKey,
		ImageKitURL:     imageKitURL,
	}

	session, err := client.createSession()
	if err != nil {
		return nil, err
	}
	client.session = session
	client.uploader = client.createUploader()

	return client, err
}

func (c *Client) SingleUpload(file *model.SingleFile, filePath string) (*s3manager.UploadOutput, error) {
	contentType := "binary/octet-stream"

	if len(file.Header.Header["Content-Type"]) > 0 {
		contentType = file.Header.Header["Content-Type"][0]
	}

	upload, err := c.uploader.Upload(&s3manager.UploadInput{
		Bucket:      aws.String(c.bucket),
		ACL:         aws.String("public-read"),
		Key:         aws.String(filePath + timePrefix() + file.Header.Filename),
		Body:        file.File,
		ContentType: &contentType,
	})

	if err != nil {
		return nil, err
	}

	if c.ImageKitURL != "" {
		upload.Location = strings.Replace(upload.Location, "storysdk.s3.eu-north-1.amazonaws.com", c.ImageKitURL, 1)
	} else {
		upload.Location = strings.Replace(upload.Location, "storysdk.s3.eu-north-1.amazonaws.com", "storysdk.imgix.net", 1)
	}

	return upload, err
}

func (c *Client) SingleUploadByBuf(buf []byte, filePath, contentType string) (*s3manager.UploadOutput, error) {
	upload, err := c.uploader.Upload(&s3manager.UploadInput{
		Bucket:      aws.String(c.bucket),
		Key:         aws.String(filePath + timePrefix() + ".webp"),
		ACL:         aws.String("public-read"),
		Body:        bytes.NewReader(buf),
		ContentType: &contentType,
	})

	if err != nil {
		return nil, err
	}

	if c.ImageKitURL != "" {
		upload.Location = strings.Replace(upload.Location, "storysdk.s3.eu-north-1.amazonaws.com", c.ImageKitURL, 1)
	} else {
		upload.Location = strings.Replace(upload.Location, "storysdk.s3.eu-north-1.amazonaws.com", "storysdk.imgix.net", 1)
	}

	return upload, err
}

func (c *Client) createSession() (*session.Session, error) {
	session, err := session.NewSession(
		&aws.Config{
			Region: &c.region,
			Credentials: credentials.NewStaticCredentials(
				c.accessKeyID,
				c.secretAccessKey,
				"",
			),
		},
	)

	if err != nil {
		return nil, err
	}

	return session, nil
}

func (c *Client) createUploader() *s3manager.Uploader {
	return s3manager.NewUploader(c.session)
}

func timePrefix() string {
	return strconv.Itoa(int(time.Now().UnixNano() / 1000000))
}
