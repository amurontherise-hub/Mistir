package services

import (
	"context"
	"log"

	"mistir/config"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

var Cld *cloudinary.Cloudinary

func InitCloudinary() {
	var err error
	Cld, err = cloudinary.NewFromParams(config.CloudName, config.CloudApiKey, config.CloudApiSecret)
	if err != nil {
		log.Fatalf("Cloudinary init failed: %v", err)
	}
	log.Println("Cloudinary connected!")
}

func UploadImage(filePath string) (string, error) {
	resp, err := Cld.Upload.Upload(context.Background(), filePath, uploader.UploadParams{})
	if err != nil {
		return "", err
	}
	return resp.SecureURL, nil
}
