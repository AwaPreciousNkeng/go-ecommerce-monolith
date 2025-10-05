package services

import (
	"context"
	"log"
	"mime/multipart"
	"os"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

func UploadImages(file multipart.File, fileName, folder string) (string, error) {
	cld, err := cloudinary.NewFromParams(
		os.Getenv("CLOUDINARY_CLOUD_NAME"),
		os.Getenv("CLOUDINARY_API_KEY"),
		os.Getenv("CLOUDINARY_API_SECRET"),
	)
	if err != nil {
		log.Println("Cloudinary config error: ", err)
		return "", err
	}

	ctx := context.Background() 
	
	cloudinaryResponse, err := cld.Upload.Upload(ctx, file, uploader.UploadParams{
		PublicID: fileName,
		Folder: folder,
	})

	if err != nil {
		log.Println("Cloudinary Upload error:", err)
		return "", err
	}
	return cloudinaryResponse.SecureURL, nil
}