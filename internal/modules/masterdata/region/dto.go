package region

type RegionItem struct {
	Code string `gorm:"column:code;type:character varying(10);primaryKey" json:"code"`
	Name string `gorm:"column:name;type:character varying(100);not null" json:"name"`
}

type RegionListBody struct {
	Data []RegionItem `json:"data"`
}

type RegionListOutput struct {
	Body RegionListBody
}

type ListRegenciesInput struct {
	ProvinceCode string `path:"province_code" doc:"Filter by province code"`
}
