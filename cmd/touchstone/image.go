package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	_ "image/png"
	"os"

	"golang.org/x/image/draw"
)

func loadImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	im, _, err := image.Decode(f)
	return im, err
}

// fit scales im down (never up) to fit in max×max, keeping its aspect ratio.
func fit(im image.Image, max int) image.Image {
	b := im.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= max && h <= max {
		return im
	}
	if w >= h {
		h = h * max / w
		w = max
	} else {
		w = w * max / h
		h = max
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), im, b, draw.Src, nil)
	return dst
}

// jpegB64: the judge gets a JPEG, since a 1024 px PNG exceeds the chat request limit (HTTP 413).
func jpegB64(path string, px, quality int) (string, error) {
	im, err := loadImage(path)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, fit(im, px), &jpeg.Options{Quality: quality}); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
