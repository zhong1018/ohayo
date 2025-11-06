package m3u8

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"math"
	"strconv"
	"sync"
)

// M3U8解析器
type M3U8Parser struct {
	parsedUrl           string             // 需解析URL
	bandWidth           int                // 带宽
	m3u8Hash            string             // m3u8 文件内容 hash 值
	isHandleAudio       bool               // 是否正在处理音频
	discontinuityTagNum int                // EXT-X-DISCONTINUITY标签数量
	nestedCount         int                // 嵌套层数
	retryCount          int                // 请求重试次数
	reqHeader           *map[string]string // 请求头
	m3U8Video           *M3U8Media         // M3U8-视频
	m3U8Audio           *M3U8Media         // M3U8-音频
}

// M3U8媒体
type M3U8Media struct {
	Info     MediaInfo      // 媒体信息
	Segments []MediaSegment // 分片列表
}

// 媒体信息
type MediaInfo struct {
	Width           int     // 宽度
	Height          int     // 高度
	BandWidth       int     // 码率
	TotalDuration   float64 // 总时长
	TotalSize       int     // 总大小(字节)
	TotalSegmentNum int     // 总片段数量
}

// 媒体片段
type MediaSegment struct {
	URI         string              // 分片地址
	Name        string              // 分片文件名
	Duration    float64             // 分片时长
	Size        int                 // 分片大小(字节)
	IsInit      bool                // 是否为初始化片段
	ByteRange   *MediaByteRangeInfo // 偏移信息
	DecryptInfo *MediaDecryptInfo   // 解密信息
}

// 偏移量信息
type MediaByteRangeInfo struct {
	Offset int // 偏移量
	Size   int // 长度
}

// 媒体解密信息
type MediaDecryptInfo struct {
	Key    []byte  // 加密KEY
	Method string  // 加密方式
	KeyURI string  // 下载KEY地址
	KeyIV  *[]byte // 解码IV
}

// 获取文件大小channel
type sizeChannelStruct struct {
	err           error
	segmentIndex  int
	contentLength int
}

// NewParser
// @Description:
// @param urlStr
// @param retryCount
// @return *M3U8Parser
// @return error
// @since 2024-07-04 11:21:18
func NewParser(urlStr string, reqHeader *map[string]string, bandWidth int) (*M3U8Parser, error) { // NewParser

	return &M3U8Parser{
		parsedUrl:  urlStr,
		bandWidth:  bandWidth,
		retryCount: 2,
		reqHeader:  reqHeader,
	}, nil
}

// FetchAndParse
// @Description: 获取并解析内容入口
// @receiver p
// @return error
// @since 2024-07-04 11:21:27
func (p *M3U8Parser) FetchAndParse() error {
	return p.fetchAndParse(p.parsedUrl)
}

// fetchAndParse
// @Description: 解析内容
// @receiver p
// @param urlStr
// @param baseResolution
// @return error
// @since 2024-07-04 11:21:35
func (p *M3U8Parser) fetchAndParse(urlStr string) error {

	// 防止嵌套太多层 正常情况下这个方法顶多进入3次  主M3u8文件1次  嵌套视频M3u8文件1次  嵌套音频M3u8文件1次
	if p.nestedCount >= 3 {
		return nil
	}
	p.nestedCount++

	if urlStr == "" {
		return nil
	}

	isRedirectReq, reqBaseUrl, bodyByte, err := httpGetWithRetry(urlStr, p.retryCount, p.reqHeader)
	if err != nil {
		return errors.New(fmt.Sprintf("下载M3u8文件内容失败: %s", err.Error()))
	}
	// 302重定向请求
	if isRedirectReq {
		urlStr = reqBaseUrl.String()
	}

	p.m3u8Hash = sha256Hash(string(bodyByte))

	if err = p.m3u8ContentParser(urlStr, bodyByte, false); err != nil {
		return err
	}

	// 如果出现discontinuity标签而且不超过5个 就忽略这个文件的中断片段
	if p.discontinuityTagNum > 0 && p.discontinuityTagNum <= 5 {
		// 重新初始化字段
		if p.isHandleAudio {
			p.m3U8Audio.Info.TotalSegmentNum = 0
			p.m3U8Audio.Info.TotalDuration = 0
			p.m3U8Audio.Info.TotalSize = 0
			p.m3U8Audio.Segments = []MediaSegment{}
		} else {
			p.m3U8Video.Info.TotalSegmentNum = 0
			p.m3U8Video.Info.TotalDuration = 0
			p.m3U8Video.Info.TotalSize = 0
			p.m3U8Video.Segments = []MediaSegment{}
		}

		p.discontinuityTagNum = 0
		p.nestedCount = 0

		if err = p.m3u8ContentParser(urlStr, bodyByte, true); err != nil {
			return err
		}
	}

	return nil
}

// contentParser
// @Description: M3U8文件内容解析
// @receiver p
// @param urlStr
// @param bodyByte
// @param handleDiscontinuity
// @return error
// @since 2024-10-18 16:22:38
func (p *M3U8Parser) m3u8ContentParser(urlStr string, bodyByte []byte, handleDiscontinuity bool) error {

	var body = bytes.NewBuffer(bodyByte)
	scanner := bufio.NewScanner(body)

	// 初始化标签解析器
	tag, err := newTagParser(urlStr, p.bandWidth)
	if err != nil {
		return errors.New(fmt.Sprintf("初始化M3u8标签解析失败: %s", err.Error()))
	}

	tag.parserNested = false
	tag.handleDiscontinuity = handleDiscontinuity
	// 开始逐行扫描
	row := 1
	for scanner.Scan() {
		tag.currentRow = row

		line := scanner.Text()

		// 解析行
		err := tag.ParseLine(line, p)
		if err != nil {
			return err
		}

		// 第一行的时候判断是否有标头
		if tag.currentRow == 1 && !tag.foundExtM3u {
			return errors.New("非标准M3u8文件")
		}

		// 已读取到结束标签
		if tag.foundEndList {
			// 有遇到不按规范将结束标签放到中间 所以先不break
			// break
		}

		row++
	}

	if err := scanner.Err(); err != nil {
		return errors.New("读取M3u8文件内容失败")
	}

	// videoNested不为空表示出现了嵌套,设置白名单后再次解析
	videoNested := tag.GetVideoNested()
	if videoNested != nil {
		// 处理URI白名单
		var videoAllowRow, audioAllowRow int
		videoAllowRow = videoNested.Row
		audioNested := tag.GetAudioNested()
		for _, audioInfo := range audioNested {
			// 如果有指定音频ID
			if videoNested.Audio != "" {
				if audioInfo.GroupId == videoNested.Audio {
					audioAllowRow = audioInfo.Row
					if audioInfo.Default == "YES" {
						break
					}
				}
			} else {
				audioAllowRow = audioInfo.Row
			}
		}

		body = bytes.NewBuffer(bodyByte)
		scanner = bufio.NewScanner(body)

		// 初始化新的标签解析器
		newTag, err := newTagParser(urlStr, p.bandWidth)
		if err != nil {
			return errors.New(fmt.Sprintf("初始化嵌套M3u8标签解析失败: %s", err.Error()))
		}

		newTag.parserNested = true
		newTag.handleDiscontinuity = handleDiscontinuity
		newTag.videoAllowRow = videoAllowRow
		newTag.audioAllowRow = audioAllowRow

		// 开始逐行扫描
		row = 1
		for scanner.Scan() {
			newTag.currentRow = row

			line := scanner.Text()

			// 解析行
			err := newTag.ParseLine(line, p)
			if err != nil {
				return err
			}

			// 第一行的时候判断是否有标头
			if newTag.currentRow == 1 && !newTag.foundExtM3u {
				return errors.New("非标准M3u8文件")
			}

			// 已读取到结束标签
			if newTag.foundEndList {
				// 有遇到不按规范将结束标签放到中间 所以先不break
				// break
			}

			row++
		}
	}

	return nil
}

// GetM3u8Hash
//
//	@Description: 获取 m3u8 文件内容 hash 值
//	@receiver p
//	@return string
//	@since 2024-08-29 16:24:38
func (p *M3U8Parser) GetM3u8Hash() string {
	return p.m3u8Hash
}

// GetVideoSegments
// @Description: 获取视频所有片段
// @receiver p
// @return []MediaSegment
// @since 2024-07-04 11:28:48
func (p *M3U8Parser) GetVideoSegments() []MediaSegment {
	if p.m3U8Video == nil {
		return []MediaSegment{}
	}

	return p.m3U8Video.Segments
}

// GetVideoResolution
// @Description: 获取视频分辨率
// @receiver p
// @return string
// @since 2024-07-04 11:29:03
func (p *M3U8Parser) GetVideoResolution() (int, int, int) {
	if p.m3U8Video == nil {
		return 0, 0, 0
	}

	return p.m3U8Video.Info.BandWidth, p.m3U8Video.Info.Width, p.m3U8Video.Info.Height
}

// GetVideoInfo
// @Description: 获取视频信息
// @receiver p
// @return *MediaInfo
// @since 2024-07-09 16:20:54
func (p *M3U8Parser) GetVideoInfo() *MediaInfo {
	if p.m3U8Video == nil {
		return nil
	}

	return &p.m3U8Video.Info
}

// GetVideoTotalDuration
// @Description: 获取视频播放总时长
// @receiver p
// @return float64
// @since 2024-07-04 11:29:10
func (p *M3U8Parser) GetVideoTotalDuration() float64 {
	if p.m3U8Video == nil {
		return 0
	}
	return p.m3U8Video.Info.TotalDuration
}

// GetVideoTotalSize
// @Description: 获取视频文件总大小
// @receiver p
// @return int
// @since 2024-07-04 11:29:15
func (p *M3U8Parser) GetVideoTotalSize() int {
	if p.m3U8Video == nil {
		return 0
	}

	return p.m3U8Video.Info.TotalSize
}

// GetAudioSegments
// @Description: 获取音频所有片段
// @receiver p
// @return []MediaSegment
// @since 2024-07-04 11:28:48
func (p *M3U8Parser) GetAudioSegments() []MediaSegment {
	if p.m3U8Audio == nil {
		return []MediaSegment{}
	}

	return p.m3U8Audio.Segments
}

// GetAudioInfo
// @Description: 获取音频信息
// @receiver p
// @return *MediaInfo
// @since 2024-07-09 16:20:54
func (p *M3U8Parser) GetAudioInfo() *MediaInfo {
	if p.m3U8Audio == nil {
		return nil
	}

	return &p.m3U8Audio.Info
}

// GetAudioTotalDuration
// @Description: 获取音频播放总时长
// @receiver p
// @return float64
// @since 2024-07-04 11:29:10
func (p *M3U8Parser) GetAudioTotalDuration() float64 {
	if p.m3U8Audio == nil {
		return 0
	}
	return p.m3U8Audio.Info.TotalDuration
}

// GetAudioTotalSize
// @Description: 获取音频文件总大小
// @receiver p
// @return int
// @since 2024-07-04 11:29:15
func (p *M3U8Parser) GetAudioTotalSize() int {
	if p.m3U8Audio == nil {
		return 0
	}

	return p.m3U8Audio.Info.TotalSize
}

// FetchVideoSegmentSizes
// @Description: 获取视频分段文件大小
// @receiver p
// @return error
// @since 2024-07-04 11:29:35
func (p *M3U8Parser) FetchVideoSegmentSizes() error {

	if p.m3U8Video == nil {
		return nil
	}

	wg := &sync.WaitGroup{}
	jobCh := make(chan struct{}, int(math.Min(500, float64(len(p.m3U8Video.Segments)))))
	resCh := make(chan sizeChannelStruct, len(p.m3U8Video.Segments))

	// 并发获取大小
	for i, segment := range p.m3U8Video.Segments {
		jobCh <- struct{}{}
		wg.Add(1)
		go func(index int, segment MediaSegment) {
			defer func() {
				wg.Done()
				<-jobCh
			}()

			channelRet := sizeChannelStruct{
				err:           nil,
				segmentIndex:  index,
				contentLength: segment.Size,
			}

			if channelRet.contentLength == 0 {
				header, err := httpHeadWithRetry(segment.URI, p.retryCount, p.reqHeader)
				length, _ := strconv.Atoi(header.Get("Content-Length"))

				channelRet.contentLength = length
				channelRet.err = err
			}

			resCh <- channelRet
		}(i, segment)
	}

	// 等待执行完成
	wg.Wait()

	// 关闭通道
	close(jobCh)
	close(resCh)

	// 读取通道数据
	for chData := range resCh {
		if chData.err != nil {
			continue
		}

		p.m3U8Video.Segments[chData.segmentIndex].Size = chData.contentLength
		p.m3U8Video.Info.TotalSize += chData.contentLength
	}

	return nil
}

// FetchAudioSegmentSizes
// @Description: 获取音频分段文件大小
// @receiver p
// @return error
// @since 2024-07-09 16:24:25
func (p *M3U8Parser) FetchAudioSegmentSizes() error {

	if p.m3U8Audio == nil {
		return nil
	}

	wg := &sync.WaitGroup{}
	jobCh := make(chan struct{}, int(math.Min(500, float64(len(p.m3U8Audio.Segments)))))
	resCh := make(chan sizeChannelStruct, len(p.m3U8Audio.Segments))

	// 并发获取大小
	for i, segment := range p.m3U8Audio.Segments {
		jobCh <- struct{}{}
		wg.Add(1)
		go func(index int, segment MediaSegment) {
			defer func() {
				wg.Done()
				<-jobCh
			}()

			channelRet := sizeChannelStruct{
				err:           nil,
				segmentIndex:  index,
				contentLength: segment.Size,
			}

			if channelRet.contentLength == 0 {
				header, err := httpHeadWithRetry(segment.URI, p.retryCount, p.reqHeader)
				length, _ := strconv.Atoi(header.Get("Content-Length"))

				channelRet.contentLength = length
				channelRet.err = err
			}

			resCh <- channelRet
		}(i, segment)
	}

	// 等待执行完成
	wg.Wait()

	// 关闭通道
	close(jobCh)
	close(resCh)

	// 读取通道数据
	for chData := range resCh {
		if chData.err != nil {
			continue
		}

		p.m3U8Audio.Segments[chData.segmentIndex].Size = chData.contentLength
		p.m3U8Audio.Info.TotalSize += chData.contentLength
	}

	return nil
}
