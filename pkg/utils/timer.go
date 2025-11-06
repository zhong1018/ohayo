package utils

import (
	"strconv"
	"time"

	"github.com/golang-module/carbon/v2"
)

const StanderYearMonth = "200601"
const StanderDateTime = "2006-01-02 15:04:05"
const StanderDate = "2006-01-02"
const RangeIncreaseTypeDay = 1
const RangeIncreaseTypeMonth = 2

func JsTimeToUnix() int64 {
	return time.Now().UnixNano() / 1e6
}

func NowDateTime() string {
	return time.Now().Format(StanderDateTime)
}

func NowDate() string {
	return time.Now().UTC().Format(StanderDate)
}

func YesterdayDate() string {
	return time.Now().UTC().AddDate(0, 0, -1).Format(StanderDate)
}

func UnixTs() int {
	return int(time.Now().Unix())
}

func TsToDateTime(ts int) string {
	return time.Unix(int64(ts), 0).Format(StanderDateTime)
}

func DateTimeToTs(dateTime string) int {
	ts := carbon.Parse(dateTime, carbon.UTC).Timestamp()
	return int(ts)
}

func GetTodayStartAndEndUnixTs() (int, int) {
	startOfSecond := carbon.Now(carbon.UTC).StartOfDay().Timestamp()
	endOfSecond := carbon.Now(carbon.UTC).EndOfDay().Timestamp()
	return int(startOfSecond), int(endOfSecond)
}

func GetYesterdayStartAndEndUnixTs() (int, int) {
	startOfSecond := carbon.Yesterday().StartOfDay().Timestamp()
	endOfSecond := carbon.Yesterday().EndOfDay().Timestamp()
	return int(startOfSecond), int(endOfSecond)
}

func GetDayStartAndEndUnixTs(date string) (int, int) {
	c := carbon.Parse(date, carbon.UTC)
	startOfSecond := c.StartOfDay().Timestamp()
	endOfSecond := c.EndOfDay().Timestamp()
	return int(startOfSecond), int(endOfSecond)
}

// GetTimeRange
// @Description:
// @param startTimestamp
// @param endTimestamp
// @param increaseType 1按天 2按月
// @param dateFormat
// @param timestamp
// @return []string
// @since 2025-01-15 11:33:05
func GetTimeRange(startTimestamp, endTimestamp int, increaseType int, dateFormat string, timestamp bool) []string {
	startTime := carbon.CreateFromTimestamp(int64(startTimestamp), carbon.UTC).StartOfDay()
	endTime := carbon.CreateFromTimestamp(int64(endTimestamp), carbon.UTC).StartOfDay()

	var rangeArr []string
	for currentTime := startTime; currentTime.Lte(endTime); {
		if timestamp {
			rangeArr = append(rangeArr, strconv.Itoa(int(currentTime.Timestamp())))
		} else {
			rangeArr = append(rangeArr, currentTime.Format(dateFormat))
		}

		// Increment time by 1 day or 1 month
		if increaseType == RangeIncreaseTypeDay {
			currentTime = currentTime.AddDays(1)
		} else if increaseType == RangeIncreaseTypeMonth {
			currentTime = currentTime.AddMonths(1)
		}
	}

	return rangeArr
}
