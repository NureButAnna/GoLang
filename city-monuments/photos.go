package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	maxUploadSize = 50 << 20
	maxPhotos     = 20
)

var photoExtensions = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

func savePhotos(r *http.Request) ([]NewPhoto, error) {
	photos := []NewPhoto{}
	for i := 0; i < maxPhotos; i++ {
		files := r.MultipartForm.File[fmt.Sprintf("photo_%d", i)]
		if len(files) == 0 {
			continue
		}
		imgUrl, err := savePhoto(files[0])
		if err != nil {
			removePhotos(photos)
			return nil, err
		}
		photos = append(photos, NewPhoto{
			Url:  imgUrl,
			Date: r.FormValue(fmt.Sprintf("photo_date_%d", i)),
		})
	}
	return photos, nil
}

func savePhoto(header *multipart.FileHeader) (string, error) {
	file, err := header.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}

	ext, ok := photoExtensions[http.DetectContentType(data)]
	if !ok {
		return "", errors.New("Дозволено лише фото JPG, PNG і WEBP")
	}

	if err := os.MkdirAll("images", 0755); err != nil {
		return "", err
	}

	out, err := os.CreateTemp("images", time.Now().Format("20060102")+"_*"+ext)
	if err != nil {
		return "", err
	}
	_, err = out.Write(data)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(out.Name())
		return "", err
	}
	return "images/" + filepath.Base(out.Name()), nil
}

func removePhotos(photos []NewPhoto) {
	for _, p := range photos {
		if err := os.Remove(p.Url); err != nil {
			log.Println(err)
		}
	}
}

func getImages(monumentId int) ([]Image, error) {
	rows, err := database.Query("SELECT image_id, img_url, photo_date FROM Images WHERE monument_id = ? ORDER BY image_id", monumentId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	images := []Image{}
	for rows.Next() {
		img := Image{}
		if err := rows.Scan(&img.Id, &img.Url, &img.Date); err != nil {
			return nil, err
		}
		images = append(images, img)
	}
	return images, rows.Err()
}
