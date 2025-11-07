package model

const (
	LocationTypeCountry = 1 // 国家
	LocationTypeProvince = 2 // 省份
	LocationTypeCity = 3 // 城市
)

var HaveStateCountryIdList = []int{
	1,757,1517,2197,2356,4031,
} // 有省份的国家列表 中国 澳大利亚 韩国 马来西亚 美国 英国 港澳台

const TableNameLocation = "location"

type Location struct {
	ID int `gorm:"column:id;type:int;primaryKey;autoIncrement:true;comment:主键ID" json:"id"` // id
	Name string `gorm:"column:name;type:varchar(255);not null;default '';comment:位置名称" json:"name"` // 位置名称
	Type int `gorm:"column:type;type:tinyint;not null;default 0;comment:位置类型 1: 国家 2: 省份 3: 城市" json:"type"` // 位置类型 1: 国家 2: 省份 3: 城市
	ParentID int `gorm:"column:parent_id;type:int;not null;default 0;comment:父级位置ID" json:"parent_id"` // 父级位置ID
	Sort int `gorm:"column:sort;type:smallint;not null;default 0;comment:排序" json:"sort"` // 排序
	Abbr string `gorm:"column:abbr;type:varchar(50);not null;default '';comment:中文拼音缩写" json:"abbr"` // 中文拼音缩写
}

func (l *Location) TableName() string {
	return TableNameLocation
}
