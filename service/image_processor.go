package service

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"io"
	"time"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"
	"github.com/jorenkoyen/go-logger"
	"github.com/jorenkoyen/go-logger/log"
)

const (
	MaxImageDimension = 1080 // max width or height
	WebPQuality       = 80.0 // WebP compression quality
)

type ImageProcessor struct {
	logger        *logger.Logger
	uploadService *UploadService
	interval      time.Duration
}

// NewImageProcessor creates a new image processor service which will transform images into optimized formats.
func NewImageProcessor(uploadService *UploadService, interval time.Duration) *ImageProcessor {
	return &ImageProcessor{
		logger:        log.WithName("image-processor"),
		uploadService: uploadService,
		interval:      interval,
	}
}

// Start will begin the image processing pipeline which will periodically check for files waiting to be processed.
func (ip *ImageProcessor) Start(ctx context.Context) {
	ip.logger.Tracef("Starting image processor with fixed interval of %s", ip.interval)
	ticker := time.NewTicker(ip.interval)

	for {
		select {
		case <-ticker.C:
			ip.flush(ctx)
		case <-ctx.Done():
			ip.logger.Debug("Stopping image processor as cancel signal has been received")
			return
		}
	}
}

// flush will read the incoming directory and start optimizing images.
func (ip *ImageProcessor) flush(ctx context.Context) {
	entries, err := ip.uploadService.GetIncomingImages(ctx)
	if err != nil {
		ip.logger.Errorf("Failed to list incoming images: %v", err)
		return
	}

	if len(entries) == 0 {
		return
	}

	for _, entry := range entries {
		output, err := ip.handle(ctx, entry)
		if err != nil {
			ip.logger.Errorf("Failed to proceess file=%s (rsn=%v)", entry, err)
			ip.uploadService.MarkIncomingImageAsFailed(ctx, entry)
		} else {
			ip.uploadService.MarkIncomingImageAsProcessed(ctx, entry, output)
		}
	}
}

// handle will process a single file and optimize it accordingly.
func (ip *ImageProcessor) handle(ctx context.Context, target string) (io.Reader, error) {
	img, err := imaging.Open(target, imaging.AutoOrientation(true))
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	// resize to max dimensions
	img = ip.resize(img, MaxImageDimension)

	// encode using webp
	return ip.encode(img, WebPQuality)
}

func (ip *ImageProcessor) resize(img image.Image, maxDim int) image.Image {
	w := img.Bounds().Dx()
	h := img.Bounds().Dy()

	if w <= maxDim && h <= maxDim {
		// no resize needed
		return img
	}

	var newWidth, newHeight int
	if w >= h {
		newWidth = maxDim
		newHeight = int(float64(h) * float64(maxDim) / float64(w))
	} else {
		newHeight = maxDim
		newWidth = int(float64(w) * float64(maxDim) / float64(h))
	}

	return imaging.Resize(img, newWidth, newHeight, imaging.Lanczos)
}

func (ip *ImageProcessor) encode(img image.Image, quality float32) (io.Reader, error) {
	var buf bytes.Buffer
	opts := &webp.Options{
		Lossless: false,
		Quality:  quality,
	}

	if err := webp.Encode(&buf, img, opts); err != nil {
		return nil, fmt.Errorf("failed to encode using webp: %w", err)
	}

	return &buf, nil
}
