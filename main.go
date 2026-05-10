package main

// TODO: cache images
// TODO: split into multiple files
// TODO: add constants for image directory and default quality
// TODO: add context with timeout for image processing

import (
	"fmt"
	"image/draw"
	"image/jpeg"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"

	"image"
	"math/rand"
)

type img struct {
    ID     string  `json:"id"`
    Src    string  `json:"src"`
    Alt    string  `json:"alt"`
}

func main() {
	images := []img{
    {ID: "1", Src: "./images/bowie-87-singing.jpg", Alt: "David Bowie singing."},
    {ID: "2", Src: "./images/bowie-95-singing.jpg", Alt: "David Bowie singing."},
    {ID: "3", Src: "./images/bowie-aladdin-sane.jpg", Alt: "David Bowie in Aladdin Sane makeup."},
    {ID: "4", Src: "./images/bowie-heroes.jpg", Alt: "David Bowie album artwork for 'Heroes'."},
}
  slog.Info("Starting server...")

	router := gin.Default()
	router.GET("/", func (c *gin.Context) { resizeImage(c, images) })
	router.GET("/:width/:height", func (c *gin.Context) { resizeImage(c, images) })
	router.GET("/:width", func (c *gin.Context) { resizeImage(c, images) })
	router.Run("localhost:8080")
}

/**
 * Returns a random image from the provided slice of images.
 */
func getRandomImage(images []img) string {
	randomImage := images[rand.Intn(len(images))]
	return filepath.Join(".", randomImage.Src)
}

/**
 * Parses the width and height parameters from the URL and converts them to integers.
 * Returns the width and height as integers, or an error if the parameters are invalid.
 */
func parseDimensions(w, h string) (int, int, error) {
	widthInt, err := strconv.Atoi(w)
	if err != nil {
		slog.Error("Invalid width", "error", err)
		return 0, 0, fmt.Errorf("Invalid width: %v", err)
	}
	heightInt, err := strconv.Atoi(h)
	if err != nil {
		slog.Error("Invalid height", "error", err)
		return 0, 0, fmt.Errorf("Invalid height: %v", err)
	}
	return widthInt, heightInt, nil
}

/**
 * Crops the given image to the specified rectangle.
 * If the image supports the SubImage method, it uses that for efficient cropping.
 * Otherwise, it creates a new image and draws the cropped region onto it.
 */
func cropImage(src image.Image, rect image.Rectangle) image.Image {
    if subImager, ok := src.(interface{ SubImage(image.Rectangle) image.Image }); ok {
        return subImager.SubImage(rect)
    }
    // Fallback: Create a new image and draw the cropped region
    cropped := image.NewRGBA(rect)
    draw.Draw(cropped, cropped.Bounds(), src, rect.Min, draw.Src)
    return cropped
}

/** Crops the given image to the center with the specified target width and height.
 * It calculates the appropriate crop dimensions to maintain the aspect ratio and centers the crop.
 */
func cropCenter(src image.Image, targetWidth, targetHeight int) image.Image {
    bounds := src.Bounds()
    srcWidth := bounds.Dx()
    srcHeight := bounds.Dy()

    targetAspect := float64(targetWidth) / float64(targetHeight)
    srcAspect := float64(srcWidth) / float64(srcHeight)

    var cropWidth, cropHeight int

    if srcAspect > targetAspect {
        // Original is wider than target: crop height to match target aspect ratio
        cropHeight = srcHeight
        cropWidth = int(float64(cropHeight) * targetAspect)
    } else {
        // Original is taller than target: crop width to match target aspect ratio
        cropWidth = srcWidth
        cropHeight = int(float64(cropWidth) / targetAspect)
    }

    // Center the crop
    x0 := (srcWidth - cropWidth) / 2
    y0 := (srcHeight - cropHeight) / 2

    cropRect := image.Rect(x0, y0, x0+cropWidth, y0+cropHeight)
    return cropImage(src, cropRect)
}

/** Handles the image resizing request. It retrieves the width and height parameters from the URL,
 * opens a random image, decodes it, and then crops it to the specified dimensions before encoding
 * it back to JPEG and sending it in the response.
 */
func resizeImage(c *gin.Context, images []img) {
    width := c.Param("width")
    height := c.Param("height")

    if height == "" {
        height = width
    }

    srcFile, err := os.Open(getRandomImage(images))
    if err != nil {
				slog.Error("Error opening image", "error", err)
        http.Error(c.Writer, "Error opening image: %v", http.StatusInternalServerError)
        return
    }
    defer srcFile.Close()

    srcImage, _, err := image.Decode(srcFile)
    if err != nil {
				slog.Error("Error decoding image", "error", err)
        http.Error(c.Writer, "Error decoding image: %v", http.StatusInternalServerError)
        return
    }
		defer srcFile.Close()

		widthInt, heightInt, err := parseDimensions(width, height)
		if err != nil {
			slog.Error("Invalid dimensions", "error", err)
			http.Error(c.Writer, "Invalid dimensions: %v", http.StatusBadRequest)
			return
		}
		defer srcFile.Close()

		// if no width and height params passed, return uncropped image
    if widthInt == 0 || heightInt == 0 {
			  c.Header("Content-Type", "image/jpeg")
				err := jpeg.Encode(c.Writer, srcImage, &jpeg.Options{Quality: 90})
				if err != nil {
						slog.Error("Failed to encode image", "error", err)
						http.Error(c.Writer, "Failed to encode image: %v", http.StatusInternalServerError)
						return
				}
        return
    }
		defer srcFile.Close()

		// if width or height are negative values
		if widthInt < 0 || heightInt < 0 {
			slog.Error("Dimensions must be positive integers", "error", err)
			http.Error(c.Writer, "Dimensions must be positive integers", http.StatusInternalServerError)
			return
		}
		defer srcFile.Close()

    // Crop to the target aspect ratio and center
    croppedImage := cropCenter(srcImage, widthInt, heightInt)

    c.Header("Content-Type", "image/jpeg")
    err = jpeg.Encode(c.Writer, croppedImage, &jpeg.Options{Quality: 90})
    if err != nil {
				slog.Error("Failed to encode image", "error", err)
        http.Error(c.Writer, "Failed to encode image: %v", http.StatusInternalServerError)
        return
    }
		defer srcFile.Close()
}