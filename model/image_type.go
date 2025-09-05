package model

type ImageType string

const (
	ImageTypePNG  ImageType = "png"
	ImageTypeJPEG ImageType = "jpeg"
)

func (it ImageType) Extension() string {
	switch it {
	case ImageTypePNG:
		return "png"
	case ImageTypeJPEG:
		return "jpeg"
	default:
		return "unknown"
	}
}

// DetectImageTypeFromMime will return the correctly associated image type based on the content type MIME.
// If the image type is not supported it will return an error.
func DetectImageTypeFromMime(mime string) (ImageType, error) {
	switch mime {
	case "image/png":
		return ImageTypePNG, nil
	case "image/jpeg":
		return ImageTypeJPEG, nil
	default:
		return "", ErrImageTypeNotSupported
	}
}
