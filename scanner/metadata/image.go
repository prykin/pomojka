package metadata

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
)

type JPEGExtractor struct{}

func (j *JPEGExtractor) Supports(file *os.File) bool {
	buffer := make([]byte, 3)
	file.Read(buffer)
	file.Seek(0, 0)
	return len(buffer) >= 3 && buffer[0] == 0xFF && buffer[1] == 0xD8 && buffer[2] == 0xFF
}

func (j *JPEGExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "image/jpeg",
		"format":    "JPEG",
	}

	buffer := make([]byte, 1024)
	n, err := file.Read(buffer)
	if err != nil && n == 0 {
		return meta, err
	}

	// Try to extract dimensions from SOF marker
	for i := 0; i < n-8; i++ {
		if buffer[i] == 0xFF && (buffer[i+1] >= 0xC0 && buffer[i+1] <= 0xC3) {
			height := int(buffer[i+5])*256 + int(buffer[i+6])
			width := int(buffer[i+7])*256 + int(buffer[i+8])
			meta["width"] = width
			meta["height"] = height
			break
		}
	}

	meta["has_exif"] = strings.Contains(string(buffer[:n]), "Exif")

	return meta, nil
}

type PNGExtractor struct{}

func (p *PNGExtractor) Supports(file *os.File) bool {
	buffer := make([]byte, 8)
	file.Read(buffer)
	file.Seek(0, 0)
	return len(buffer) >= 8 && buffer[0] == 0x89 && string(buffer[1:4]) == "PNG" && string(buffer[4:8]) == "\r\n\x1a\n"
}

func (p *PNGExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "image/png",
		"format":    "PNG",
	}

	buffer := make([]byte, 30)
	n, err := file.Read(buffer)
	if err != nil && n < 24 {
		return meta, err
	}

	// PNG dimensions are in the IHDR chunk (bytes 16-23)
	if n >= 24 {
		width := binary.BigEndian.Uint32(buffer[16:20])
		height := binary.BigEndian.Uint32(buffer[20:24])
		meta["width"] = int(width)
		meta["height"] = int(height)
	}

	// Check for color type and bit depth (bytes 24-25 in file)
	if n >= 26 {
		bitDepth := buffer[24]
		colorType := buffer[25]
		meta["bit_depth"] = int(bitDepth)
		meta["color_type"] = int(colorType)
		meta["has_alpha"] = colorType == 4 || colorType == 6
	}

	return meta, nil
}

type GIFExtractor struct{}

func (g *GIFExtractor) Supports(file *os.File) bool {
	buffer := make([]byte, 6)
	file.Read(buffer)
	file.Seek(0, 0)
	return len(buffer) >= 6 && (string(buffer[:6]) == "GIF87a" || string(buffer[:6]) == "GIF89a")
}

func (g *GIFExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "image/gif",
		"format":    "GIF",
	}

	buffer := make([]byte, 10)
	n, err := file.Read(buffer)
	if err != nil && n < 10 {
		return meta, err
	}

	if n >= 10 {
		width := int(buffer[6]) + int(buffer[7])*256
		height := int(buffer[8]) + int(buffer[9])*256
		meta["width"] = width
		meta["height"] = height

		version := string(buffer[:6])
		meta["version"] = version
		meta["has_animation"] = version == "GIF89a"
	}

	return meta, nil
}

type SVGExtractor struct{}

func (s *SVGExtractor) Supports(file *os.File) bool {
	return strings.ToLower(filepath.Ext(file.Name())) == ".svg"
}

func (s *SVGExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "image/svg+xml",
		"format":    "SVG",
	}

	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && n == 0 {
		return meta, err
	}

	content := string(buffer[:n])

	meta["is_valid_svg"] = strings.Contains(content, "<svg") && strings.Contains(content, "xmlns")

	if strings.Contains(content, "viewBox=") {
		meta["has_viewbox"] = true
	} else {
		meta["has_viewbox"] = false
	}

	meta["has_width"] = strings.Contains(content, "width=")
	meta["has_height"] = strings.Contains(content, "height=")

	return meta, nil
}

type BMPExtractor struct{}

func (b *BMPExtractor) Supports(file *os.File) bool {
	buffer := make([]byte, 2)
	file.Read(buffer)
	file.Seek(0, 0)
	return len(buffer) >= 2 && string(buffer) == "BM"
}

func (b *BMPExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "image/bmp",
		"format":    "BMP",
	}

	buffer := make([]byte, 30)
	n, err := file.Read(buffer)
	if err != nil && n < 26 {
		return meta, err
	}

	if n >= 26 {
		width := binary.LittleEndian.Uint32(buffer[18:22])
		height := binary.LittleEndian.Uint32(buffer[22:26])
		meta["width"] = int(width)
		meta["height"] = int(height)

		fileSize := binary.LittleEndian.Uint32(buffer[2:6])
		meta["file_size"] = int(fileSize)
	}

	if n >= 30 {
		bitsPerPixel := binary.LittleEndian.Uint16(buffer[28:30])
		meta["bits_per_pixel"] = int(bitsPerPixel)
	}

	return meta, nil
}

type TIFFExtractor struct{}

func (t *TIFFExtractor) Supports(file *os.File) bool {
	buffer := make([]byte, 4)
	file.Read(buffer)
	file.Seek(0, 0)
	return len(buffer) >= 4 && ((buffer[0] == 0x49 && buffer[1] == 0x49 && buffer[2] == 0x2A && buffer[3] == 0x00) || (buffer[0] == 0x4D && buffer[1] == 0x4D && buffer[2] == 0x00 && buffer[3] == 0x2A))
}

func (t *TIFFExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "image/tiff",
		"format":    "TIFF",
	}

	buffer := make([]byte, 8)
	n, err := file.Read(buffer)
	if err != nil && n < 8 {
		return meta, err
	}

	if n >= 8 {
		var endian binary.ByteOrder = binary.LittleEndian
		if string(buffer[:2]) == "MM" {
			endian = binary.BigEndian
		}

		meta["endianness"] = "little"
		if endian == binary.BigEndian {
			meta["endianness"] = "big"
		}

		ifdOffset := endian.Uint32(buffer[4:8])
		meta["ifd_offset"] = int(ifdOffset)
		meta["has_ifd"] = ifdOffset > 0
	}

	return meta, nil
}
