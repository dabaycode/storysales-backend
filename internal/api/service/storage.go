package service

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"github.com/kolesa-team/go-webp/encoder"
	"github.com/kolesa-team/go-webp/webp"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"gitlab.com/softeamapps/storysdk-backend/pkg/uploader"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type StorageService struct {
	storageRepo repository.Storages
	s3          *uploader.Client
}

func NewStorageService(storageRepo repository.Storages, s3 *uploader.Client) *StorageService {
	return &StorageService{
		storageRepo: storageRepo,
		s3:          s3,
	}
}

func (s *StorageService) StorageCreate(ctx context.Context, userID primitive.ObjectID, input *model.StorageInputCreate, file *model.SingleFile) (*model.StorageResponse, error) {
	arrType := strings.Split(file.Header.Filename, ".")
	fileType := arrType[len(arrType)-1]

	var err error
	var uploadOutput = new(s3manager.UploadOutput)

	if fileType == "png" || fileType == "jpg" {
		uploadOutput, err = s.convertFile(file, input, fileType, userID)

		if err != nil {
			return nil, err
		}
	} else {
		uploadOutput, err = s.uploadFile(input.Path, userID.Hex(), file)

		if err != nil {
			return nil, err
		}
	}

	input.CreatorID = userID
	input.VersionID = uploadOutput.VersionID
	input.UploadID = uploadOutput.UploadID
	input.ETag = uploadOutput.ETag
	input.FileURL = uploadOutput.Location

	currentTime := time.Now()
	input.CreatedAt = currentTime
	input.UpdatedAt = currentTime

	strorageObjectID, err := s.storageRepo.StorageCreate(ctx, input)
	if err != nil {
		return nil, err
	}

	storageResponse := &model.StorageResponse{
		ID:      strorageObjectID,
		FileURL: input.FileURL,
	}

	return storageResponse, nil
}

func (s *StorageService) StorageUpdate(ctx context.Context, storageID string, userID primitive.ObjectID, input *model.StorageInputUpdate, file *model.SingleFile) (*model.StorageResponse, error) {
	storageObjectID, err := stringIDToObjectID(storageID)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	uploadOutput, err := s.uploadFile(input.Path, userID.Hex(), file)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	input.CreatorID = userID
	input.VersionID = uploadOutput.VersionID
	input.UploadID = &uploadOutput.UploadID
	input.ETag = uploadOutput.ETag
	input.FileURL = &uploadOutput.Location
	input.UpdatedAt = time.Now()

	if err = s.storageRepo.StorageUpdate(ctx, storageObjectID, userID, input); err != nil {
		return nil, err
	}

	storageResponse := &model.StorageResponse{
		ID:      storageObjectID,
		FileURL: *input.FileURL,
	}

	return storageResponse, nil
}

func (s *StorageService) StorageShow(ctx context.Context, storageID string, userID primitive.ObjectID) (*model.StorageResponse, error) {
	storageObjectID, err := stringIDToObjectID(storageID)
	if err != nil {
		return nil, err
	}

	storageResponse := &model.StorageResponse{
		ID: storageObjectID,
	}

	storage, err := s.storageRepo.StorageFindByIDCreatorID(ctx, storageObjectID, userID)
	if err != nil {
		return storageResponse, err
	}

	if strings.HasPrefix(storage.FileURL, "https://storysdk.s3.eu-north-1.amazonaws.com") {
		if s.s3.ImageKitURL != "" {
			storageResponse.FileURL = strings.Replace(storage.FileURL, "storysdk.s3.eu-north-1.amazonaws.com", s.s3.ImageKitURL, 1)
		} else {
			storageResponse.FileURL = strings.Replace(storage.FileURL, "storysdk.s3.eu-north-1.amazonaws.com", "storysdk.imgix.net", 1)
		}
	} else {
		storageResponse.FileURL = storage.FileURL
	}

	return storageResponse, nil
}

func (s *StorageService) StorageDelete(ctx context.Context, storageID string, userID primitive.ObjectID) error {
	storageObjectID, err := stringIDToObjectID(storageID)
	if err != nil {
		return err
	}

	return s.storageRepo.StorageDelete(ctx, storageObjectID, userID)
}

func (s *StorageService) uploadFile(entityPath, id string, singleFile *model.SingleFile) (*s3manager.UploadOutput, error) {
	return s.s3.SingleUpload(singleFile, uploadBufPath(entityPath, id))
}

func (s *StorageService) convertFile(file *model.SingleFile, input *model.StorageInputCreate, fileType string, userID primitive.ObjectID) (*s3manager.UploadOutput, error) {
	var img image.Image
	var err error

	switch fileType {
	case "jpg":
		img, err = jpeg.Decode(file.File)
		if err != nil {
			logrus.Error(err)
			return nil, err
		}
	case "png":
		img, err = png.Decode(file.File)
		if err != nil {
			logrus.Error(err)
			return nil, err
		}
	}

	options, err := encoder.NewLossyEncoderOptions(encoder.PresetDefault, 100)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	var buf bytes.Buffer
	if err := webp.Encode(&buf, img, options); err != nil {
		logrus.Error(err)
		return nil, err
	}

	return s.s3.SingleUploadByBuf(buf.Bytes(), uploadBufPath(input.Path, userID.Hex()), "image/webp")
}

func uploadBufPath(entityPath, id string) string {
	if entityPath[len(entityPath):] != "/" {
		entityPath += "/"
	}

	return entityPath + id + "/"
}

func stringIDToObjectID(id string) (primitive.ObjectID, error) {
	storageObjectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		err = fmt.Errorf("id is of invalid type %s", id)
		logrus.Error(err)
		return storageObjectID, err
	}

	return storageObjectID, nil
}
