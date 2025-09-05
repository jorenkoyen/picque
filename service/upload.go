package service

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/jorenkoyen/go-logger"
	"github.com/jorenkoyen/go-logger/log"
	"github.com/jorenkoyen/picque/model"

	_ "image/jpeg"
	_ "image/png"
)

const (
	IncomingDir  = "incoming"
	ProcessedDir = "processed"
	FailedDir    = "failed"
	OriginalDir  = "original"
)

type UploadService struct {
	logger    *logger.Logger
	directory string
}

// NewUploadService creates a new service responsible for uploading images.
func NewUploadService(directory string) *UploadService {
	svc := &UploadService{
		logger:    log.WithName("upload-service"),
		directory: directory,
	}

	// make sure that directory exists
	svc.logger.Tracef("Preparing directory=%s if not already present", directory)
	err := os.MkdirAll(filepath.Join(directory, IncomingDir), os.ModePerm)
	if err != nil {
		svc.logger.Fatalf("Failed to create incoming directory: %v", err)
	}
	err = os.MkdirAll(filepath.Join(directory, ProcessedDir), os.ModePerm)
	if err != nil {
		svc.logger.Fatalf("Faield to create processed diretory: %v", err)
	}
	err = os.MkdirAll(filepath.Join(directory, FailedDir), os.ModePerm)
	if err != nil {
		svc.logger.Fatalf("Faield to create failed diretory: %v", err)
	}
	err = os.MkdirAll(filepath.Join(directory, OriginalDir), os.ModePerm)
	if err != nil {
		svc.logger.Fatalf("Faield to create original diretory: %v", err)
	}

	return svc
}

// Upload will persist the image to disk as PNG or JPEG and log sizes.
func (us *UploadService) Upload(ctx context.Context, r io.Reader, imageType model.ImageType) error {
	filename := fmt.Sprintf("%s.%s", uuid.NewString(), imageType.Extension())
	target := filepath.Join(us.directory, IncomingDir, filename)

	file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to create target file: %w", err)
	}
	defer file.Close()

	// Write already-read bytes + remaining bytes to file
	n, err := io.Copy(file, r)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	us.logger.Debugf("Uploaded image with name=%s (type=%s, written=%s)", filename, imageType, ByteSize(n))
	return nil
}

// GetImageList lists the available images that have been uploaded.
func (us *UploadService) GetImageList(ctx context.Context) ([]model.Photo, error) {
	entries, err := os.ReadDir(filepath.Join(us.directory, ProcessedDir))
	if err != nil {
		return nil, fmt.Errorf("unable to read directory: %w", err)
	}

	photos := make([]model.Photo, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			us.logger.Warningf("Failed to get file info for file=%s: %v", entry.Name(), err)
			continue // skip this image
		}

		photo := model.Photo{
			Filename:  entry.Name(),
			Timestamp: info.ModTime(),
		}

		photos = append(photos, photo)
	}

	return photos, nil
}

// GetIncomingImages lists the absolute paths of the images pending optimization.
func (us *UploadService) GetIncomingImages(ctx context.Context) ([]string, error) {
	dir := filepath.Join(us.directory, IncomingDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to list incoming directory: %w", err)
	}

	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			// skip directories
			continue
		}

		// construct absolute path
		target, _ := filepath.Abs(filepath.Join(dir, entry.Name()))
		files = append(files, target)
	}

	return files, nil
}

// MarkIncomingImageAsFailed will move the incoming image to a separate failed folder.
func (us *UploadService) MarkIncomingImageAsFailed(ctx context.Context, failedFile string) {
	filename := filepath.Base(failedFile)
	target := filepath.Join(us.directory, FailedDir, filename)
	_ = os.Rename(failedFile, target)
}

// MarkIncomingImageAsProcessed will move the original image to a separate original folder.
func (us *UploadService) MarkIncomingImageAsProcessed(ctx context.Context, processFile string, output io.Reader) {
	filename := filepath.Base(processFile)

	{
		// move original file to 'original' directory
		target := filepath.Join(us.directory, OriginalDir, filename)
		_ = os.Rename(processFile, target)
	}

	{
		// write output to 'processed' folder
		filenameWithoutExtension := filename[0:strings.Index(filename, ".")]
		target := filepath.Join(us.directory, ProcessedDir, fmt.Sprintf("%s.webp", filenameWithoutExtension))
		size, err := WriteFileAtomic(target, output)
		if err != nil {
			us.logger.Errorf("Faieled to write proccessed file (fn=%s) : %v", filename, err)
		}

		us.logger.Debugf("Processed image with name=%s (size=%s)", filename, ByteSize(size))
	}
}

// GetImage will return the file of the image as stored on disk.
func (us *UploadService) GetImage(ctx context.Context, filename string) (*os.File, error) {
	dir := filepath.Join(us.directory, ProcessedDir)
	return os.OpenInRoot(dir, filename)
}

// ByteSize formats a size in bytes into a human-readable string.
func ByteSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB",
		float64(bytes)/float64(div), "KMGTPE"[exp])
}

func WriteFileAtomic(dstPath string, r io.Reader) (int64, error) {
	dir := filepath.Dir(dstPath)

	tmpFile, err := os.CreateTemp(dir, "picque.temp")
	if err != nil {
		return 0, err
	}

	// Make sure to clean up on error
	defer func() {
		tmpFile.Close()
		_ = os.Remove(tmpFile.Name())
	}()

	// 2. Stream copy
	var written int64 = 0
	if written, err = io.Copy(tmpFile, r); err != nil {
		return 0, err
	}

	// 3. Sync to disk
	if err = tmpFile.Sync(); err != nil {
		return 0, err
	}

	if err = tmpFile.Close(); err != nil {
		return 0, err
	}

	// 4. Rename to final path (atomic on most OSes)
	return written, os.Rename(tmpFile.Name(), dstPath)
}
