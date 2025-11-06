package utils

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
)

/**
@Description:
@Author: MingQun Zhang
@Date: 2022/11/29
**/

// ImageDim
// @Description:
// @since 2022-11-29 14:23:01
type ImageDim struct {
	Width  int `json:"width"`  // 宽
	Height int `json:"height"` // 高
}

// DecodeImageWidthHeight 解析图片的宽高信息
// @Description: 解析图片的宽高信息
// @param imgBytes
// @param fileType
// @return *ImageDim
// @return error
// @since 2022-11-29 14:23:07
func DecodeImageWidthHeight(imgBytes []byte) (*ImageDim, error) {

	imgObj, _, err := image.Decode(bytes.NewReader(imgBytes))
	if err == nil {
		return &ImageDim{
			Width:  imgObj.Bounds().Size().X,
			Height: imgObj.Bounds().Size().Y,
		}, nil
	}

	return nil, err
}

func GetImageWidthHeight(filePath string) (int, int, error) {
	// 打开图片文件
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Println("Error:", err)
		return 0, 0, err
	}
	defer file.Close()

	// 解码图片文件
	img, _, err := image.Decode(file)
	if err != nil {
		fmt.Println("Error:", err)
		return 0, 0, err
	}

	// 获取图片的宽度和高度
	bounds := img.Bounds()
	width := bounds.Max.X
	height := bounds.Max.Y
	return width, height, nil
}
