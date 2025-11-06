// internal/model/location_xml.go
package model

import (
	"encoding/xml"
)

// XML数据结构模型
type CNLocalist struct {
	XMLName   xml.Name  `xml:"Location"`
	Countries []Country `xml:"CountryRegion"`
}

type Country struct {
	XMLName xml.Name `xml:"CountryRegion"`
	Name    string   `xml:"Name,attr"`
	Code    string   `xml:"Code,attr"`
	// 有些国家只有地区，没有省份
	States []State `xml:"State"`
}

type State struct {
	XMLName xml.Name `xml:"State"`
	Name    string   `xml:"Name,attr"`
	Code    string   `xml:"Code,attr"`
	Cities  []City   `xml:"City"`
}

type City struct {
	XMLName xml.Name `xml:"City"`
	Name    string   `xml:"Name,attr"`
	Code    string   `xml:"Code,attr"`
}
