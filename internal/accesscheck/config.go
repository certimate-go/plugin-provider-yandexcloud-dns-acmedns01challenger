package accesscheck

const accessProviderType = "yandexcloud"

type accessConfig struct {
	FolderId          string `json:"folderId"`
	ServiceAccountKey string `json:"serviceAccountKey"`
}
