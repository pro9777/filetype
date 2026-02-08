package filetype

func Match(buf []byte) (Kind, error) {
	if len(buf) < 12 {
		return Unknown, ErrCannotReadHeader
	}

	switch {
	case isZIP(buf):
		return Kind{ZIP, ".zip", "application/zip"}, nil
	case isJPEG(buf):
		return Kind{JPEG, ".jpg", "image/jpeg"}, nil
	case isPNG(buf):
		return Kind{PNG, ".png", "image/png"}, nil
	case isWEBP(buf, len(buf)):
		return Kind{WEBP, ".webp", "image/webp"}, nil
	case isHEIC(buf, len(buf)):
		return Kind{HEIC, ".heic", "image/heic"}, nil
	case isAVIF(buf, len(buf)):
		return Kind{AVIF, ".avif", "image/avif"}, nil
	case isGIF(buf):
		return Kind{GIF, ".gif", "image/gif"}, nil
	case isBMP(buf):
		return Kind{BMP, ".bmp", "image/bmp"}, nil
	case isTIFF(buf):
		return Kind{TIFF, ".tiff", "image/tiff"}, nil
	case isICO(buf):
		return Kind{ICO, ".ico", "image/x-icon"}, nil
	case isPDF(buf):
		return Kind{PDF, ".pdf", "application/pdf"}, nil
	}

	return Unknown, ErrUnsupportedFormat
}
