package utils

import (
    "strings"
    "github.com/mozillazg/go-pinyin"
)

// ConvertToPinyin 将中文转换为拼音
func ConvertToPinyin(text string, withTone bool, separator string) string {
    if text == "" {
        return ""
    }

    args := pinyin.NewArgs()
    if withTone {
        args.Style = pinyin.Tone // 带声调，如：zhōng
    } else {
        args.Style = pinyin.Normal // 不带声调，如：zhong
    }

    // 转换为拼音数组
    pinyinSlice := pinyin.Pinyin(text, args)

    // 将拼音数组拼接为字符串
    var result []string
    for _, py := range pinyinSlice {
        if len(py) > 0 {
            result = append(result, py[0])
        }
    }

    return strings.Join(result, separator)
}

// ConvertToPinyinWithInitials 转换为拼音首字母
func ConvertToPinyinWithInitials(text string, separator string) string {
    if text == "" {
        return ""
    }

    args := pinyin.NewArgs()
    args.Style = pinyin.FirstLetter // 只取首字母

    pinyinSlice := pinyin.Pinyin(text, args)

    var result []string
    for _, py := range pinyinSlice {
        if len(py) > 0 {
            result = append(result, py[0])
        }
    }

    return strings.Join(result, separator)
}

// 快捷函数
func ToPinyin(text string) string {
    return ConvertToPinyin(text, false, " ")
}

// ToPinyinWithTone 将中文转换为带声调的拼音
func ToPinyinWithTone(text string) string {
    return ConvertToPinyin(text, true, " ")
}

// ToPinyinInitials 将中文转换为拼音首字母
func ToPinyinInitials(text string) string {
    return ConvertToPinyinWithInitials(text, "")
}
