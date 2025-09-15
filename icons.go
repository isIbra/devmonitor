package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
)

// Create a simple circle icon
func createCircleIcon(fillColor color.RGBA) []byte {
	size := 16
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	// Fill with transparent background
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, color.RGBA{0, 0, 0, 0})
		}
	}

	// Draw circle
	center := size / 2
	radius := 6

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := x - center
			dy := y - center
			distance := dx*dx + dy*dy

			if distance <= radius*radius {
				img.Set(x, y, fillColor)
			}
		}
	}

	// Convert to PNG bytes
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

// Get white circle icon
func getWhiteIcon() []byte {
	return createCircleIcon(color.RGBA{255, 255, 255, 255})
}

// Get red circle icon
func getRedIcon() []byte {
	return createCircleIcon(color.RGBA{255, 0, 0, 255})
}

// Alternative: Base64 encoded simple icons (if above doesn't work)
func getWhiteIconBase64() []byte {
	// Simple white circle as base64 PNG
	iconData := "iVBORw0KGgoAAAANSUhEUgAAABAAAAAQCAYAAAAf8/9hAAAABHNCSVQICAgIfAhkiAAAAAlwSFlzAAAAdgAAAHYBTnsmCAAAABl0RVh0U29mdHdhcmUAd3d3Lmlua3NjYXBlLm9yZ5vuPBoAAAFYSURBVDiNpZM9SwNBEIafgwQSCxsrwcJCG1sLG0uxsLW0sLBQsLGwsLW0sLBQG0uxsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwswsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGwsLW0sLCwsLGgoAAAAASUVORK5CYII="

	decoded, _ := base64.StdEncoding.DecodeString(iconData)
	return decoded
}
