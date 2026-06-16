package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"time"

	"gitua/internal/config"
	perrors "gitua/pkg/errors"

	"gitua/internal/model"
	"gitua/internal/repository"

	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"
)

type FileService struct {
	DB repository.DBStore
	Quota *QuotaService
}

func NewFileService(db repository.DBStore, quota *QuotaService) *FileService {
	return &FileService{DB: db, Quota: quota}
}


type UploadInitReq struct {
	RepositoryID  uint   `json:"repository_id" binding:"required"`
	BranchName    string `json:"branch_name"`
	FilePath      string `json:"file_path"`
	FileName      string `json:"file_name" binding:"required"`
	FileSize      int64  `json:"file_size" binding:"required"`
	FileMD5       string `json:"file_md5" binding:"required,len=32"`
	CurrentUserID uint   `json:"-"` // ✨ 安全增强：追加当前操作用户 ID 上下文
}

type UploadInitResp struct {
	Strategy       string `json:"strategy"`
	UploadID       string `json:"upload_id"`
	ChunkSize      int64  `json:"chunk_size"`
	UploadedChunks []int  `json:"uploaded_chunks"`
}

type UploadCompleteReq struct {
	UploadID string `json:"upload_id" binding:"required"`
}

// CheckRepositoryWriteAccess 🛡️ 核心多租户轻量 RBAC 权限矩阵判定器
func (s *FileService) CheckRepositoryWriteAccess(ctx context.Context, repoID, userID uint) error {
	var member model.RepositoryMember
	err := s.DB.WithContext(ctx).
		Where("repository_id = ? AND user_id = ?", repoID, userID).
		First(&member).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%w: 您没有对该仓库的写入权限", perrors.ErrForbidden)
		}
		return err
	}

	// reporter 只有只读查看权，无法执行文件写入/初始化/合并
	if member.Role == "reporter" {
		return fmt.Errorf("%w: 您没有对该仓库的写入权限", perrors.ErrForbidden)
	}

	return nil
}

// InitializeUpload 处理分块上传的初始化与秒传预检（加入多租户严格防护）
func (s *FileService) InitializeUpload(ctx context.Context, req UploadInitReq) (*UploadInitResp, error) {
	// 🎯 【安全防线第一步】：核验当前操作人是否有权向此目标仓库推送代码/文件
	if err := s.CheckRepositoryWriteAccess(ctx, req.RepositoryID, req.CurrentUserID); err != nil {
		return nil, err
	}

	// Quota check: verify enough space before upload
	if err := s.Quota.ReserveQuota(ctx, req.RepositoryID, req.FileSize); err != nil {
		return nil, err
	}

	bucketName := config.GlobalConfig.Minio.BucketName
	chunkSize := int64(5 * 1024 * 1024) // 默认 5MB 切片

	// 1. 完整性检索：检查该 MD5 是否在全系统内有完工记录（秒传）
	var sameFile model.FileMetadata
	err := s.DB.WithContext(ctx).Where("file_md5 = ? AND status = ?", req.FileMD5, "completed").First(&sameFile).Error
	if err == nil {
		return &UploadInitResp{
			Strategy: "instant",
			UploadID: sameFile.UploadID,
		}, nil
	}

	// 2. 断点检索：检查该文件在当前仓库下是否有未完工的上传任务
	var existTask model.FileMetadata
	err = s.DB.WithContext(ctx).Where("repository_id = ? AND file_md5 = ? AND status = ?", req.RepositoryID, req.FileMD5, "uploading").First(&existTask).Error
	if err == nil {
		coreClient := minio.Core{Client: repository.MinioClient}
		partsResult, pErr := coreClient.ListObjectParts(ctx, bucketName, existTask.MinioObjectName, existTask.UploadID, 0, 1000)
		if pErr == nil {
			var uploadedChunks []int
			for _, part := range partsResult.ObjectParts {
				uploadedChunks = append(uploadedChunks, part.PartNumber)
			}
			return &UploadInitResp{
				Strategy:       "resume",
				UploadID:       existTask.UploadID,
				ChunkSize:      chunkSize,
				UploadedChunks: uploadedChunks,
			}, nil
		}
	}

	// 3. 全新上传：向 MinIO 初始化多段上传任务
	minioObjectName := fmt.Sprintf("repo_%d/%s/%d_%s", req.RepositoryID, req.BranchName, time.Now().UnixNano(), req.FileName)
	coreClient := minio.Core{Client: repository.MinioClient}
	uploadID, err := coreClient.NewMultipartUpload(ctx, bucketName, minioObjectName, minio.PutObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("MinIO 任务初始化失败: %v", err)
	}

	// 4. 元数据落库持久化
	newMeta := model.FileMetadata{
		RepositoryID:    req.RepositoryID,
		BranchName:      req.BranchName,
		FilePath:        req.FilePath,
		FileName:        req.FileName,
		FileSize:        req.FileSize,
		FileMD5:         req.FileMD5,
		UploadID:        uploadID,
		MinioObjectName: minioObjectName,
		Status:          "uploading",
	}
	if err := s.DB.WithContext(ctx).Create(&newMeta).Error; err != nil {
		return nil, err
	}

	return &UploadInitResp{
		Strategy:       "fresh",
		UploadID:       uploadID,
		ChunkSize:      chunkSize,
		UploadedChunks: []int{},
	}, nil
}

// UploadChunk 接收切片流并直传（加入防越权保护）
func (s *FileService) UploadChunk(ctx context.Context, currentUserID uint, uploadID string, chunkNumber int, body io.Reader, size int64) error {
	// 🎯 【安全防线第二步】：根据客户端给定的 upload_id 捞出元数据
	var meta model.FileMetadata
	err := s.DB.WithContext(ctx).Where("upload_id = ? AND status = ?", uploadID, "uploading").First(&meta).Error
	if err != nil {
		return errors.New("上传任务未找到或已被冻结")
	}

	// 联合核验：利用元数据里的 RepositoryID 强制进行二次越权核验
	if err := s.CheckRepositoryWriteAccess(ctx, meta.RepositoryID, currentUserID); err != nil {
		return err
	}

	bucketName := config.GlobalConfig.Minio.BucketName
	coreClient := minio.Core{Client: repository.MinioClient}

	_, err = coreClient.PutObjectPart(ctx, bucketName, meta.MinioObjectName, uploadID, chunkNumber, body, size, minio.PutObjectPartOptions{})
	return err
}

// CompleteUpload 合并切片完成上传（加入防越权保护）
func (s *FileService) CompleteUpload(ctx context.Context, currentUserID uint, req UploadCompleteReq) error {
	// 🎯 【安全防线第三步】：根据 upload_id 捞出元数据并验证归属
	var meta model.FileMetadata
	err := s.DB.WithContext(ctx).Where("upload_id = ? AND status = ?", req.UploadID, "uploading").First(&meta).Error
	if err != nil {
		return errors.New("无法找到对应的有效上传任务")
	}

	// 联合核验：防止合并请求时发生横向越权篡改
	if err := s.CheckRepositoryWriteAccess(ctx, meta.RepositoryID, currentUserID); err != nil {
		return err
	}

	bucketName := config.GlobalConfig.Minio.BucketName
	coreClient := minio.Core{Client: repository.MinioClient}

	partsResult, err := coreClient.ListObjectParts(ctx, bucketName, meta.MinioObjectName, req.UploadID, 0, 1000)
	if err != nil {
		return fmt.Errorf("调取 MinIO 切片清单失败: %v", err)
	}
	if len(partsResult.ObjectParts) == 0 {
		return errors.New("MinIO 未检测到任何已上传的有效切片")
	}

	var completeParts []minio.CompletePart
	for _, p := range partsResult.ObjectParts {
		completeParts = append(completeParts, minio.CompletePart{
			ETag:       p.ETag,
			PartNumber: p.PartNumber,
		})
	}
	sort.Slice(completeParts, func(i, j int) bool {
		return completeParts[i].PartNumber < completeParts[j].PartNumber
	})

	_, err = coreClient.CompleteMultipartUpload(ctx, bucketName, meta.MinioObjectName, req.UploadID, completeParts, minio.PutObjectOptions{})
	if err != nil {
		return fmt.Errorf("MinIO 核心合并通知失败: %v", err)
	}

	// 更新元数据状态为完工
	err = s.DB.WithContext(ctx).Model(&meta).Updates(map[string]interface{}{
		"status":     "completed",
		"updated_at": time.Now(),
	}).Error

	return err
}


// CreateDir creates a directory entry in the virtual file tree
func (s *FileService) CreateDir(ctx context.Context, repoID uint, branch, dirPath, dirName string, userID uint) error {
	if err := s.CheckRepositoryWriteAccess(ctx, repoID, userID); err != nil {
		return err
	}
	meta := model.FileMetadata{
		RepositoryID: repoID,
		BranchName:   branch,
		FilePath:     dirPath,
		FileName:     dirName,
		IsDir:        true,
		Status:       "completed",
	}
	return s.DB.WithContext(ctx).Create(&meta).Error
}

// DeleteFile soft-deletes a file or directory metadata entry
func (s *FileService) DeleteFile(ctx context.Context, repoID uint, fileID uint, userID uint) error {
	if err := s.CheckRepositoryWriteAccess(ctx, repoID, userID); err != nil {
		return err
	}
	var meta model.FileMetadata
	if err := s.DB.WithContext(ctx).Where("id = ? AND repository_id = ?", fileID, repoID).First(&meta).Error; err != nil {
		return fmt.Errorf("%w: file not found", perrors.ErrNotFound)
	}
	return s.DB.WithContext(ctx).Delete(&meta).Error
}

// RenameFile updates the file_name of a metadata record
func (s *FileService) RenameFile(ctx context.Context, repoID uint, fileID uint, newName string, userID uint) error {
	if err := s.CheckRepositoryWriteAccess(ctx, repoID, userID); err != nil {
		return err
	}
	return s.DB.WithContext(ctx).Model(&model.FileMetadata{}).
		Where("id = ? AND repository_id = ?", fileID, repoID).
		Update("file_name", newName).Error
}

// DownloadFile returns the MinIO object data for a completed file
func (s *FileService) DownloadFile(ctx context.Context, repoID uint, fileID uint) (io.ReadCloser, string, error) {
	var meta model.FileMetadata
	if err := s.DB.WithContext(ctx).Where("id = ? AND repository_id = ? AND status = ?", fileID, repoID, "completed").First(&meta).Error; err != nil {
		return nil, "", fmt.Errorf("%w: file not found", perrors.ErrNotFound)
	}
	obj, err := repository.MinioClient.GetObject(ctx, config.GlobalConfig.Minio.BucketName, meta.MinioObjectName, minio.GetObjectOptions{})
	if err != nil {
		return nil, "", err
	}
	return obj, meta.FileName, nil

}
// MoveFile changes the virtual file_path of a metadata record (cross-directory move)
func (s *FileService) MoveFile(ctx context.Context, repoID, fileID uint, newPath string, userID uint) error {
	if err := s.CheckRepositoryWriteAccess(ctx, repoID, userID); err != nil {
		return err
	}
	if err := s.DB.WithContext(ctx).Model(&model.FileMetadata{}).
		Where("id = ? AND repository_id = ?", fileID, repoID).
		Update("file_path", newPath).Error; err != nil {
		return fmt.Errorf("move file failed: %w", err)
	}
	return nil
}
