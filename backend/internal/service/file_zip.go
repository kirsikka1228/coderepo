package service

import (
	"archive/zip"
	"context"
	"fmt"
	"io"

	"gitua/internal/config"
	"gitua/internal/model"
	"gitua/internal/repository"

	"github.com/minio/minio-go/v7"
)

// DownloadFilesAsZip streams a ZIP archive of the requested files
func (s *FileService) DownloadFilesAsZip(ctx context.Context, repoID uint, fileIDs []uint) (io.ReadCloser, error) {
	if len(fileIDs) == 0 {
		return nil, fmt.Errorf("no file ids provided")
	}
	pr, pw := io.Pipe()
	zipWriter := zip.NewWriter(pw)

	go func() {
		defer pw.Close()
		defer zipWriter.Close()
		bucketName := config.GlobalConfig.Minio.BucketName

		for _, fileID := range fileIDs {
			var meta model.FileMetadata
			if err := s.DB.WithContext(ctx).Where("id = ? AND repository_id = ? AND status = ?", fileID, repoID, "completed").First(&meta).Error; err != nil {
				continue
			}
			obj, err := repository.MinioClient.GetObject(ctx, bucketName, meta.MinioObjectName, minio.GetObjectOptions{})
			if err != nil {
				continue
			}
			entry, err := zipWriter.Create(meta.FileName)
			if err != nil {
				obj.Close()
				continue
			}
			io.Copy(entry, obj)
			obj.Close()
		}
	}()

	return pr, nil
}