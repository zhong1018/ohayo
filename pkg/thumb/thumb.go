package thumb

import (
	"bytes"
	"fmt"
	"image"
	"io"
	"net/http"
	"os"
	"os/exec"

	"ohayo/pkg/docker"
	"ohayo/pkg/wslogger"

	_ "golang.org/x/image/webp"

	"github.com/disintegration/imaging"
	"github.com/rwcarlsen/goexif/exif"
)

// Resize
//
//	@Description: 缩放+裁剪
//	@param dir
//	@param imageUrl
//	@param width
//	@param height
//	@return string
//	@return error
//	@since 2024-07-26 17:12:35
func Resize(dir, imageUrl string, width, height int) (string, error) {
	src, err := imaging.Open(imageUrl)
	if err != nil {
		return "", err
	}

	// 缩放+裁剪
	// dsc := imaging.Fill(src, width, height, imaging.Center, imaging.Lanczos)
	// 缩放 只要缩放
	dsc := imaging.Fit(src, width, height, imaging.Lanczos)
	thumbUrl := dir + "/thumbnail.jpg"
	err = imaging.Save(dsc, thumbUrl)
	return thumbUrl, err
}

func ResizeByImageUrl(imageUrl string, output string, width, height int, fileExt string) error {
	tmpFile := output + "." + fileExt
	cmd := exec.Command("wget", imageUrl, "-O", tmpFile)
	_, err := cmd.Output()
	if err != nil {
		return err
	}

	err = ResizeImageUseVips(tmpFile, output, width)
	defer os.Remove(tmpFile)

	return err
}

// ResizeByImageUrl 通过图片的URL 地址生成缩略图
func ResizeByImageUrlOld(imageUrl string, output string, width, height int, fileExt string) error {
	resp, err := http.Get(imageUrl)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 流式解码图片和EXIF
	src, exifData, err := decodeImageStream(resp.Body)
	if err != nil {
		// 不支持用 ffmpeg 转换下
		// 内容输出到文件里
		tmpFile := output + "." + fileExt
		cmd := exec.Command("wget", imageUrl, "-O", tmpFile)
		_, err = cmd.Output()
		if err != nil {
			return err
		}

		_, stderr, err := docker.Exec([]string{"vips", "copy", tmpFile, output})
		if err != nil {
			if stderr != nil {
				err = fmt.Errorf("vips stderr=%s, %w", stderr.String(), err)
			}
			return err
		}

		src, err = imaging.Open(output)
		if err != nil {
			return err
		}
		// 删除文件
		err = os.Remove(tmpFile)
		if err != nil {
			wslogger.Warnf("Failed to delete thumb temp file %s: %v", tmpFile, err)
		}
	}

	// 调整方向
	if exifData != nil {
		if orientation, err := exifData.Get(exif.Orientation); err == nil {
			switch orientation.String() {
			case "1": // 正常，不需要处理
			case "3":
				src = imaging.Rotate180(src)
			case "6":
				src = imaging.Rotate270(src)
			case "8":
				src = imaging.Rotate90(src)
			}
		}
	}

	dsc := imaging.Fit(src, width, height, imaging.Lanczos)
	err = imaging.Save(dsc, output)

	// 显式释放资源
	src = nil
	dsc = nil

	return err
}

func decodeImageStream(r io.Reader) (image.Image, *exif.Exif, error) {
	var buf bytes.Buffer
	tee := io.TeeReader(r, &buf)

	img, _, err := image.Decode(tee)
	if err != nil {
		return nil, nil, err
	}

	exifData, err := exif.Decode(&buf)
	if err != nil {
		return img, nil, nil // EXIF 解码失败不影响图片处理
	}

	return img, exifData, nil
}

// ResizeByVideoUrl 使用 ffmpeg 视频地址生成缩略图
// @Description:
// @param videoUrl
// @param output
// @param duration
// @param width
// @param height
// @return string ffmpeg 输出的信息
// @return error
// @since 2024-12-26 11:05:26
func ResizeByVideoUrl(videoUrl string, output string, duration float32, width, height int) (string, error) {
	// docker exec -it uffmpeg ffmpeg -i 'video_url' -vf "select=gte(n\,10)" -vframes 1 -f image2 -vcodec mjpeg /tmp/thumb/output2.jpg
	// 创建 Docker 客户端
	// 截取第几秒的封面
	captureSecond := 0
	if int(duration) >= 4 {
		captureSecond = 3
	}
	captureFile := output + "_capture.jpg"
	cmd := []string{
		"ffmpeg",
		"-i", videoUrl,
		"-ss", fmt.Sprintf("%d", captureSecond),
		"-vframes", "1",
		"-y", "/" + captureFile,
	}
	ffmpegOutput, err := execFFMpeg(cmd)
	if err != nil {
		// 可能是视频实现时长和ffmpeg 里的时长不对，这时用另一种方式处理
		cmd = []string{
			"ffmpeg",
			"-i", videoUrl,
			"-vf", "select=not(mod(n\\,10)),setpts=N/FRAME_RATE/TB",
			"-vframes", "1",
			"-y", "/" + captureFile,
		}

		ffmpegOutput, err = execFFMpeg(cmd)
		if err != nil {
			return ffmpegOutput, err
		}
		// src, err = imaging.Open(output)
	}

	// dsc := imaging.Fit(src, width, height, imaging.Lanczos)
	// err = imaging.Save(dsc, output)

	err = ResizeImageUseVips(captureFile, output, width)
	defer os.Remove(captureFile)

	return ffmpegOutput, err
}

// ResizeImageUseVips
// @Description: 用 vips 生成缩略图
// @param imageFile
// @param thumbFile
// @param width
// @return error
// @since 2025-02-20 18:51:31
func ResizeImageUseVips(imageFile, thumbFile string, width int) error {
	_, stderr, err := docker.Exec([]string{"vips", "thumbnail", "/" + imageFile, "/" + thumbFile, fmt.Sprintf("%d", width)})
	if err != nil {
		if stderr != nil {
			err = fmt.Errorf("vips stderr=%s, %w", stderr.String(), err)
		}
		return err
	}

	return nil
}

// execFFMpeg
// @Description: 执行 ffmpeg
// @param cmd
// @param output
// @return string
// @return error
// @since 2025-01-15 17:28:52
func execFFMpeg(cmd []string) (string, error) {
	_, stderr, err := docker.Exec(cmd)
	var ffmpegOutput string
	if stderr != nil {
		ffmpegOutput = stderr.String()
	}
	if err != nil {
		// 如果字符串字符数大于400，就从倒数第400个字符开始切片
		stderrStrLen := len(ffmpegOutput)
		if stderrStrLen > 400 {
			ffmpegOutput = ffmpegOutput[stderrStrLen-400:]
		}
		err = fmt.Errorf("ffmpeg stderr=%s, %w", ffmpegOutput, err)
		return ffmpegOutput, err
	}

	return ffmpegOutput, nil
}
