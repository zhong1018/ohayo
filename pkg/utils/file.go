package utils

import (
	"fmt"
	"os"
)

var imageExt = []string{
	"jpg", "jpeg", "png", "gif", "bmp", "webp", "tiff", "heif", "heic", "raw", "avif", "ico", "svg", "psd", "tif",
}

var videoExt = []string{
	"3g2", "3gp", "asf", "asx", "avi", "divx", "flv", "m2ts", "m2v", "m4v", "mov", "mpg4", "mpe", "mpa", "mpv2",
	"mp4", "mpeg", "mpg", "mts", "mxf", "ogv", "rm", "webm", "wmv", "ts", "vob", "f4v", "h264", "h265", "mp2", "mkv", "xvid", "bik",
	"m1v", "mpv", "rmvb", "swf", "m3u8", "mpd", "qt", "ram", "rmj", "rms", "lavf", "cpk", "dirac", "fli", "flc", "mod",
}

var mp3Ext = []string{
	"wav", "flac", "alac", "aiff", "ape", "mp3", "aac", "ogg", "wma", "dts", "ac3", "m4a", "opus", "ra",
	"rm", "mid", "au", "ram", "qtm", "mov", "cda", "mka", "mp2", "mpa", "mpc", "ofr", "wv", "tta", "vqf",
}

var docExt = []string{
	"wps", "wpt", "doc", "docx", "dotx", "docm", "dotm", // 文字/Word 格式
	"et", "ett", "xls", "xlsx", "xlsm", "xltm", "xlsb", // 表格/Excel 格式
	"dps", "dpt", "ppt", "pps", "pot", "pptx", "ppsx", "potx", // 演示/PowerPoint 格式
	"txt", "csv", "prn", // 文本文件
	"mht", "mhtml", // 单一网页文件
	"pdf",         // Pdf 文件
	"htm", "html", // 网页文件
	"rtf", // RTF 文件
}

var zipExt = []string{
	"zip", // Zip 格式
	"rar", // RAR 格式
	"tar", // Tar 格式
	"gz",  // Gzip 格式
	"bz2", // Bzip2 格式
	"7z",  // 7-Zip 格式
	"xz",  // XZ 格式
	"iso", // ISO 格式（虽然是光盘镜像，但常用于压缩）
}

var subtitleExt = []string{
	"srt", "vtt", "webvvt",
}

func ImageFileExt() []string {
	return imageExt
}

func VideoFileExt() []string {
	return videoExt
}

func Mp3FileExt() []string {
	return mp3Ext
}

func IsHtmlFile(fileExt string) bool {
	return fileExt == ".html" || fileExt == ".htm" || fileExt == "html"
}

func IsM3u8File(fileExt string) bool {
	return fileExt == ".m3u" || fileExt == ".m3u8"
}

func CreateTmpDir(fileName string) (string, error) {
	// 获取当前工作目录
	dir, err := os.Getwd()
	if err != nil {
		fmt.Println("Error:", err)
		return "", err
	}
	dir += "/tmp/" + fileName

	fileInfo, err := os.Stat(dir)
	// 判断是否有错误发生并且目录存在
	if err == nil && fileInfo.IsDir() {
		return dir, nil
	}

	err = os.Mkdir(dir, 0755) // 创建名为 "new_folder" 的文件夹，0755 是权限位
	if err != nil {
		fmt.Println("Error creating directory:", err)
		return "", err
	}
	return dir, nil
}

func FileExists(filePath string) bool {
	_, err := os.Stat(filePath)
	return err == nil || os.IsExist(err)
}

func IsImageFile(fileExt string) bool {
	return InArray(fileExt, imageExt)
}

func IsVideoFile(fileExt string) bool {
	return InArray(fileExt, videoExt)
}

func IsMp3File(fileExt string) bool {
	return InArray(fileExt, mp3Ext)
}

func IsDocFile(fileExt string) bool {
	return InArray(fileExt, docExt)
}

func IsZipFile(fileExt string) bool {
	return InArray(fileExt, zipExt)
}

func IsSubtitleFile(fileExt string) bool {
	return InArray(fileExt, subtitleExt)
}
