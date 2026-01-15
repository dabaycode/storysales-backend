package service

import (
	"bytes"
	"context"
	"github.com/kolesa-team/go-webp/encoder"
	"github.com/kolesa-team/go-webp/webp"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/repository"
	"gitlab.com/softeamapps/storysdk-backend/pkg/browser"
	"gitlab.com/softeamapps/storysdk-backend/pkg/uploader"
	"image/png"
)

type StaticService struct {
	repos *repository.Repositories
	s3    *uploader.Client
}

func NewStaticService(repos *repository.Repositories, s3 *uploader.Client) *StaticService {
	return &StaticService{
		repos: repos,
		s3:    s3,
	}
}

func (s *StaticService) HtmlToImage(ctx context.Context, input *browser.Html2Image) (string, error) {
	data, err := browser.HtmlToImg(ctx, input)
	if err != nil {
		logrus.Error(err)
		return "", err
	}

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		logrus.Error(err)
		return "", err
	}

	options, err := encoder.NewLossyEncoderOptions(encoder.PresetDefault, 100)
	if err != nil {
		logrus.Error(err)
		return "", err
	}

	var buf bytes.Buffer
	if err := webp.Encode(&buf, img, options); err != nil {
		logrus.Error(err)
		return "", err
	}

	uploadOutput, err := s.s3.SingleUploadByBuf(buf.Bytes(), "html2image/", "image/webp")
	if err != nil {
		logrus.Error(err)
		return "", err
	}

	return uploadOutput.Location, nil
}
