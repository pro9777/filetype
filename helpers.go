package filetype

func isZIP(b []byte) bool {
	return match(b, 0x50, 0x4B, 0x03, 0x04) ||
		match(b, 0x50, 0x4B, 0x05, 0x06) ||
		match(b, 0x50, 0x4B, 0x07, 0x08)
}

func isJPEG(b []byte) bool {
	return match(b, 0xFF, 0xD8, 0xFF)
}

func isPNG(b []byte) bool {
	return match(b, 0x89, 0x50, 0x4E, 0x47)
}

func isGIF(b []byte) bool {
	return match(b, 'G', 'I', 'F', '8', '7', 'a') ||
		match(b, 'G', 'I', 'F', '8', '9', 'a')
}

func isBMP(b []byte) bool {
	return match(b, 'B', 'M')
}

func isTIFF(b []byte) bool {
	return match(b, 'I', 'I', 0x2A, 0x00) ||
		match(b, 'M', 'M', 0x00, 0x2A)
}

func isICO(b []byte) bool {
	return match(b, 0x00, 0x00, 0x01, 0x00)
}

func isPDF(b []byte) bool {
	return match(b, '%', 'P', 'D', 'F')
}

func isWEBP(b []byte, n int) bool {
	return n >= 12 &&
		match(b, 'R', 'I', 'F', 'F') &&
		matchAt(b, 8, 'W', 'E', 'B', 'P')
}

func isHEIC(b []byte, n int) bool {
	if n < 12 {
		return false
	}
	return matchAt(b, 4, 'f', 't', 'y', 'p', 'h', 'e', 'i', 'c') ||
		matchAt(b, 4, 'f', 't', 'y', 'p', 'h', 'e', 'i', 'x') ||
		matchAt(b, 4, 'f', 't', 'y', 'p', 'm', 'i', 'f', '1')
}

func isAVIF(b []byte, n int) bool {
	if n < 12 {
		return false
	}
	return matchAt(b, 4, 'f', 't', 'y', 'p', 'a', 'v', 'i', 'f')
}

func match(buf []byte, sig ...byte) bool {
	if len(buf) < len(sig) {
		return false
	}
	for i := range sig {
		if buf[i] != sig[i] {
			return false
		}
	}
	return true
}

func matchAt(buf []byte, offset int, sig ...byte) bool {
	if len(buf) < offset+len(sig) {
		return false
	}
	for i := range sig {
		if buf[offset+i] != sig[i] {
			return false
		}
	}
	return true
}
