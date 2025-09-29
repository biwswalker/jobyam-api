package models

type Version struct {
	VersionID           string `gorm:"column:versionid" json:"versionid"`
	ForceUpdate         *bool  `gorm:"column:forceupdate" json:"forceupdate"`
	VersionForceUpdate  string `gorm:"column:versionforceupdate" json:"versionforceupdate"`
	ChangeLog           string `gorm:"column:changelog" json:"changelog"`
	StoreURLAndroid     string `gorm:"column:storeurl_android" json:"storeurl_android"`
	StoreURLIOS         string `gorm:"column:storeurl_ios" json:"storeurl_ios"`
}

func (Version) TableName() string {
	return "version"
}
