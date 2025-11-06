package m3u8

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
)

const (
	tagHeader               = "#EXTM3U"
	tagVersion              = "#EXT-X-VERSION"
	tagMediaSequence        = "#EXT-X-MEDIA-SEQUENCE"
	tagMedia                = "#EXT-X-MEDIA"
	tagTargetDuration       = "#EXT-X-TARGETDURATION"
	tagKey                  = "#EXT-X-KEY"
	tagDiscontinuity        = "#EXT-X-DISCONTINUITY"
	tagInitSegment          = "#EXT-X-MAP"
	tagMediaDuration        = "#EXTINF"
	tagEndList              = "#EXT-X-ENDLIST"
	tagStreamInf            = "#EXT-X-STREAM-INF"
	tagByteRange            = "#EXT-X-BYTERANGE"
	methodNone              = "NONE"
	methodAES128            = "AES-128"
	keyFormatIdentity       = "identity"
	discontinuitySegmentNum = 5
)

type TagParser struct {
	baseURL             *url.URL
	bandWidth           int  // 码率
	isSkipNested        bool // 是否跳过嵌套地址
	foundStreamInf      bool
	foundDiscontinuity  bool
	foundExtM3u         bool
	foundEndList        bool
	tmpSegment          *MediaSegment
	decryptInfo         *MediaDecryptInfo
	byteRange           *MediaByteRangeInfo // 偏移量
	tagHandlers         map[string]func(content string, p *M3U8Parser) error
	parserNested        bool // 不解析嵌套
	mediaSequence       int
	videoNested         *VideoNestedInfo
	audioNested         []AudioNestedInfo
	videoAllowRow       int
	audioAllowRow       int
	currentRow          int
	handleDiscontinuity bool
	prevByteRange       int
}

type VideoNestedInfo struct {
	Audio     string
	Bandwidth int
	Row       int
}

type AudioNestedInfo struct {
	GroupId string
	Default string
	Row     int
}

// NewTagParser
// @Description:
// @return *TagParser
// @since 2024-07-04 11:37:48
func newTagParser(urlStr string, bandWidth int) (*TagParser, error) {

	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return nil, err
	}

	parser := &TagParser{
		tagHandlers: make(map[string]func(line string, p *M3U8Parser) error),
		baseURL:     parsedURL,
		bandWidth:   bandWidth,
	}

	parser.initTagHandlers()

	return parser, nil
}

// initTagHandlers
// @Description:标签注册器
// @receiver t
// @since 2024-07-04 11:37:41
func (t *TagParser) initTagHandlers() {
	// 标准标签
	t.tagHandlers[tagHeader] = t.handleEXTM3U
	t.tagHandlers[tagMediaDuration] = t.handleEXTInf
	t.tagHandlers[tagStreamInf] = t.handleEXTXStreamInf
	t.tagHandlers[tagKey] = t.handleEXTXKey
	t.tagHandlers[tagInitSegment] = t.handleEXTXMap
	t.tagHandlers[tagEndList] = t.handleEXTEndList
	t.tagHandlers[tagMedia] = t.handleEXTMedia
	t.tagHandlers[tagByteRange] = t.handleEXTByteRange
	t.tagHandlers[tagDiscontinuity] = t.handleEXTDiscontinuity
	t.tagHandlers[tagMediaSequence] = t.handleEXTMediaSequence

	// 非标签标签
	t.tagHandlers["FILESIZE"] = t.handleFileSize
	t.tagHandlers["FILE-SIZE"] = t.handleFileSize
}

// ParseLine
// @Description: 解析行
// @receiver t
// @param line
// @param p
// @return error
// @since 2024-07-04 11:17:11
func (t *TagParser) ParseLine(line string, p *M3U8Parser) error {

	// 跳过空行
	if line == "" {
		return nil
	}

	if strings.HasPrefix(line, "#") {
		tagInfo := strings.Split(line, ":")
		for tag, handler := range t.tagHandlers {
			// 处理标准标签
			if !strings.HasPrefix(tag, "#") {
				continue
			}

			if tagInfo[0] == tag {
				tagInfo = append(tagInfo[:0], tagInfo[1:]...)
				return handler(strings.Join(tagInfo, ":"), p)
			}
		}

		// 处理可能的非标准标签
		for tag, handler := range t.tagHandlers {
			if strings.HasPrefix(tag, "#") {
				continue
			}

			if strings.Contains(line, tag) {
				return handler(line, p)
			}
		}
	}

	// 不为#开头的就是URI地址
	if !strings.HasPrefix(line, "#") {
		uri := resolveURL(t.baseURL, line)

		if t.foundStreamInf {
			if !t.isSkipNested && t.parserNested {
				return p.fetchAndParse(uri)
			}
		} else {
			// 补充临时对象数据
			if t.tmpSegment != nil {

				parsedURL, _ := url.Parse(uri)

				t.tmpSegment.Name = path.Base(parsedURL.Path)
				t.tmpSegment.URI = uri
				t.tmpSegment.DecryptInfo = t.decryptInfo
				t.tmpSegment.ByteRange = t.byteRange

				m3u8Media := t.getMediaObj(p)

				// 不超过预定片段数则清空之前的数据 (Discontinuity前通常为广告/网站片头, 一般不会太多)
				if t.foundDiscontinuity {
					if m3u8Media.Info.TotalSegmentNum <= discontinuitySegmentNum {
						m3u8Media.Info.TotalSegmentNum = 0
						m3u8Media.Info.TotalDuration = 0
						m3u8Media.Info.TotalSize = 0
						m3u8Media.Segments = []MediaSegment{}
					}

					t.foundDiscontinuity = false
				}

				m3u8Media.Segments = append(m3u8Media.Segments, *t.tmpSegment)
				m3u8Media.Info.TotalSegmentNum++

				// 写入后清空临时对象
				t.byteRange = nil
				t.tmpSegment = nil
			}
		}

		t.foundStreamInf = false
	}

	return nil
}

// handleEXTM3U
// @Description: 处理EXTM3U
// @receiver t
// @param line
// @param p
// @return error
// @since 2024-07-04 11:15:59
func (t *TagParser) handleEXTM3U(content string, p *M3U8Parser) error {

	t.foundExtM3u = true

	return nil
}

// handleEXTXKey
// @Description: 处理EXT-X-KEY
// @receiver t
// @param line
// @param p
// @return error
// @since 2024-07-04 11:15:56
func (t *TagParser) handleEXTXKey(content string, p *M3U8Parser) error {

	var decryptInfo MediaDecryptInfo
	var ivStr string
	attributes := t.matchTagAttribute(content)
	for attrKey, attrValue := range attributes {
		// 解析加密方法
		if attrKey == "METHOD" {
			if attrValue != "NONE" {
				decryptInfo.Method = attrValue
			}
		}

		// 解析KEY资源地址和获取KEY
		if attrKey == "URI" {
			keyURI := resolveURL(t.baseURL, attrValue)

			key, err := t.fetchKey(keyURI, p)
			if err != nil {
				return err
			}

			decryptInfo.KeyURI = keyURI
			decryptInfo.Key = key
		}

		// 解析IV向量
		if attrKey == "IV" {
			ivStr = attrValue
		}
	}

	// 重新写入解码信息
	if decryptInfo.Method != "" && decryptInfo.Key != nil {
		if ivStr != "" {
			iv, err := hex.DecodeString(strings.TrimPrefix(ivStr, "0x"))
			if err != nil {
				return err
			}

			decryptInfo.KeyIV = &iv
		}

		// IV等于空且当前解密方式为AES-128
		if ivStr == "" && decryptInfo.Method == "AES-128" {
			// 不存在IV属性的话使用EXT-X-MEDIA-SEQUENCE作为IV(大端字节序，左填充0)
			iv := make([]byte, 16)
			binary.BigEndian.PutUint64(iv[8:], uint64(t.mediaSequence))
			decryptInfo.KeyIV = &iv
		}

		t.decryptInfo = &decryptInfo
	}

	return nil
}

// handleEXTXStreamInf
// @Description: 处理EXT-X-STREAM-INF
// @receiver t
// @param line
// @param p
// @return error
// @since 2024-07-04 11:15:52
func (t *TagParser) handleEXTXStreamInf(content string, p *M3U8Parser) error {

	t.foundStreamInf = true
	t.isSkipNested = true
	p.isHandleAudio = false

	var videoInfo M3U8Media
	var videoAudio string
	attributes := t.matchTagAttribute(content)
	for attrKey, attrValue := range attributes {
		// 解析码率
		if attrKey == "BANDWIDTH" {
			videoInfo.Info.BandWidth, _ = strconv.Atoi(attrValue)
		}

		// 解析分辨率
		if attrKey == "RESOLUTION" {
			resolution := strings.Split(attrValue, "x")

			videoInfo.Info.Width, _ = strconv.Atoi(resolution[0])
			videoInfo.Info.Height, _ = strconv.Atoi(resolution[1])
		}

		// 解析音频
		if attrKey == "AUDIO" {
			videoAudio = attrValue
		}
	}

	// 只保留码率最高的
	if t.parserNested {
		if t.videoAllowRow != 0 && t.currentRow == t.videoAllowRow {
			t.isSkipNested = false
			p.m3U8Video = &videoInfo
		}
	} else {
		tmpVideoNested := VideoNestedInfo{
			Audio:     videoAudio,
			Bandwidth: videoInfo.Info.BandWidth,
			Row:       t.currentRow,
		}

		// 没传递 bandwidth 取最大码率的，有传递则取相等的
		if t.videoNested == nil || ((t.bandWidth == 0 && t.videoNested.Bandwidth < videoInfo.Info.BandWidth) ||
			(t.bandWidth > 0 && t.bandWidth == videoInfo.Info.BandWidth)) {
			t.isSkipNested = false
			t.videoNested = &tmpVideoNested
		}
	}

	return nil
}

// handleEXTInf
// @Description: 处理EXTINF
// @receiver t
// @param line
// @param p
// @return error
// @since 2024-07-04 11:15:48
func (t *TagParser) handleEXTInf(content string, p *M3U8Parser) error {

	m3u8Media := t.getMediaObj(p)

	attributes := strings.Split(content, ",")
	duration := parseDuration(attributes[0])

	// 每个URL片段之前必须指定该标签,所以在这个标签直接增加一个片段对象
	if t.tmpSegment == nil {
		t.tmpSegment = &MediaSegment{}
	}

	t.tmpSegment.Duration = duration

	m3u8Media.Info.TotalDuration += duration

	return nil
}

// handleEXTXMap
// @Description: 处理EXT-X-MAP
// @receiver t
// @param line
// @param p
// @return error
// @since 2024-07-04 11:15:35
func (t *TagParser) handleEXTXMap(content string, p *M3U8Parser) error {

	m3u8Media := t.getMediaObj(p)

	var initUri, uriPath string
	var byteRange *MediaByteRangeInfo

	attributes := t.matchTagAttribute(content)
	for attrKey, attrValue := range attributes {
		if attrKey == "URI" {
			initUri = resolveURL(t.baseURL, attrValue)
			parsedURL, err := url.Parse(initUri)
			if err != nil {
				return err
			}

			uriPath = parsedURL.Path
		}

		if attrKey == "BYTERANGE" {
			rangeData := strings.Split(attrValue, "@")

			size, err := strconv.Atoi(rangeData[0])
			if err != nil {
				return err
			}

			offset := t.prevByteRange
			if len(rangeData) > 1 {
				offset, err = strconv.Atoi(rangeData[1])
				if err != nil {
					return err
				}
			}
			t.prevByteRange = offset + size

			byteRange = &MediaByteRangeInfo{Offset: offset, Size: size}
		}
	}

	// 增加初始化片段
	if initUri != "" {
		// 不超过预定片段数则清空之前的数据 (Discontinuity前通常为广告/网站片头, 一般不会太多)
		if t.foundDiscontinuity {
			if m3u8Media.Info.TotalSegmentNum <= discontinuitySegmentNum {
				m3u8Media.Info.TotalSegmentNum = 0
				m3u8Media.Info.TotalDuration = 0
				m3u8Media.Info.TotalSize = 0
				m3u8Media.Segments = []MediaSegment{}
			}

			t.foundDiscontinuity = false
		}

		initSegment := MediaSegment{
			URI:         initUri,
			Name:        path.Base(uriPath),
			IsInit:      true,
			DecryptInfo: t.decryptInfo,
			ByteRange:   byteRange,
		}
		m3u8Media.Segments = append(m3u8Media.Segments, initSegment)

		m3u8Media.Info.TotalSegmentNum++
	}

	return nil
}

// handleFileSize
// @Description: 获取文件大小
// @receiver t
// @param line
// @param p
// @return error
// @since 2024-07-04 11:16:03
func (t *TagParser) handleFileSize(content string, p *M3U8Parser) error {

	m3u8Media := t.getMediaObj(p)

	re := regexp.MustCompile(`SIZE[:=](\d+)`)
	match := re.FindStringSubmatch(content)
	if len(match) > 1 {
		if t.tmpSegment == nil {
			t.tmpSegment = &MediaSegment{}
		}

		fileSize, err := strconv.Atoi(match[1])
		if err != nil {
			return err
		}
		t.tmpSegment.Size = fileSize

		m3u8Media.Info.TotalSize += t.tmpSegment.Size
	}

	return nil
}

// handleEXTEndList
// @Description: 处理EXT-X-ENDLIST
// @receiver t
// @param line
// @param p
// @return error
// @since 2024-07-04 18:29:37
func (t *TagParser) handleEXTEndList(content string, p *M3U8Parser) error {

	t.foundEndList = true

	return nil
}

// handleEXTMedia
// @Description: 处理媒体标签
// @receiver t
// @param content
// @param p
// @return error
// @since 2024-07-05 13:48:47
func (t *TagParser) handleEXTMedia(content string, p *M3U8Parser) error {

	attributes := t.matchTagAttribute(content)

	var groupId, audioUri string
	audioDefault := "NO"
	for attrKey, attrValue := range attributes {
		// 只处理音频
		if attrKey == "TYPE" {
			if attrValue != "AUDIO" {
				break
			}

			p.isHandleAudio = true
		}

		if attrKey == "GROUP-ID" {
			groupId = attrValue
		}

		if attrKey == "DEFAULT" {
			audioDefault = attrValue
		}

		// 解析音频地址
		if attrKey == "URI" {
			audioUri = attrValue
		}
	}

	if p.isHandleAudio {
		if t.parserNested {
			if t.audioAllowRow != 0 && t.currentRow == t.audioAllowRow {
				return p.fetchAndParse(resolveURL(t.baseURL, audioUri))
			}

			return nil
		}

		t.audioNested = append(t.audioNested, AudioNestedInfo{GroupId: groupId, Default: audioDefault, Row: t.currentRow})
	}

	return nil
}

// handleEXTByteRange
// @Description: 处理EXT-X-BYTERANGE
// @receiver t
// @param content
// @param p
// @return error
// @since 2024-07-26 22:07:58
func (t *TagParser) handleEXTByteRange(content string, p *M3U8Parser) error {

	attributes := strings.Split(content, "@")

	size, err := strconv.Atoi(attributes[0])
	if err != nil {
		return err
	}

	offset := t.prevByteRange
	if len(attributes) > 1 {
		offset, err = strconv.Atoi(attributes[1])
		if err != nil {
			return err
		}
	}
	t.prevByteRange = offset + size

	t.byteRange = &MediaByteRangeInfo{Offset: offset, Size: size}

	return nil
}

// handleEXTDiscontinuity
// @Description: 处理EXT-X-DISCONTINUITY
// @receiver t
// @param content
// @param p
// @return error
// @since 2024-09-14 10:44:34
func (t *TagParser) handleEXTDiscontinuity(content string, p *M3U8Parser) error {

	if t.handleDiscontinuity {
		t.foundDiscontinuity = true
	} else {
		p.discontinuityTagNum++
	}

	return nil
}

// handleEXTMediaSequence
// @Description: 处理EXT-X-MEDIA-SEQUENCE
// @receiver t
// @param content
// @param p
// @return error
// @since 2024-09-20 10:59:43
func (t *TagParser) handleEXTMediaSequence(content string, p *M3U8Parser) error {

	mediaSequence, err := strconv.Atoi(content)
	if err != nil {
		return err
	}

	t.mediaSequence = mediaSequence

	return nil
}

// getMediaObj
// @Description: 获取媒体对象
// @receiver t
// @param p
// @return m3u8Media
// @since 2024-07-05 17:49:15
func (t *TagParser) getMediaObj(p *M3U8Parser) (m3u8Media *M3U8Media) {

	if p.isHandleAudio {
		if p.m3U8Audio == nil {
			p.m3U8Audio = &M3U8Media{}
		}

		m3u8Media = p.m3U8Audio
	} else {
		if p.m3U8Video == nil {
			p.m3U8Video = &M3U8Media{}
		}

		m3u8Media = p.m3U8Video
	}

	return m3u8Media
}

// fetchKey
// @Description: 获取解码秘钥
// @receiver t
// @param keyURI
// @return []byte
// @return error
// @since 2024-07-04 11:26:56
func (t *TagParser) fetchKey(keyURI string, p *M3U8Parser) ([]byte, error) {

	// SKD类型的资源 需要有对应的密钥服务器去解密 不处理
	if strings.HasPrefix(keyURI, "skd://") {
		return nil, nil
	}

	// FTP需要登录名和密码,一般内容商才知道, 不处理
	if strings.HasPrefix(keyURI, "ftp://") {
		return nil, nil
	}

	// 内容商本地文件,无法获取到, 不处理
	if strings.HasPrefix(keyURI, "file://") {
		return nil, nil
	}

	// 嵌入式密钥数据
	if strings.HasPrefix(keyURI, "data:text/plain;base64,") {
		encodedKey := strings.TrimPrefix(keyURI, "data:text/plain;base64,")
		keyByte, err := base64.StdEncoding.DecodeString(encodedKey)
		if err != nil {
			return nil, errors.New("解码M3u8密钥失败")
		}

		return keyByte, nil
	}

	// 剩下的当HTTP处理
	_, _, bodyByte, err := httpGetWithRetry(resolveURL(t.baseURL, keyURI), p.retryCount, p.reqHeader)
	if err != nil {
		return nil, errors.New("下载M3u8解码密钥失败")
	}

	return bodyByte, nil
}

// 匹配标签值
func (t *TagParser) matchTagAttribute(tagInfo string) map[string]string {

	result := make(map[string]string)

	re := regexp.MustCompile(`([\w-]+)=("[^"]*"|[^,]+)`)

	matches := re.FindAllStringSubmatch(tagInfo, -1)

	for _, match := range matches {
		var key, value string
		if match[1] != "" {
			key = match[1]
			value = match[2]
		} else {
			key = match[3]
			value = match[4]
		}

		// 去掉值两端的双引号
		value = strings.Trim(value, "\"")
		result[key] = value
	}

	return result
}

func (t *TagParser) GetVideoNested() *VideoNestedInfo {
	return t.videoNested
}

func (t *TagParser) GetAudioNested() []AudioNestedInfo {
	return t.audioNested
}
