package pkg_es

type AddApp struct {
	ID               int      `json:"id"`
	Name             string   `json:"name"`
	ShortDescription string   `json:"short_description"`
	IconUrl          string   `json:"icon_url"`
	DownloadUrl      string   `json:"download_url"`
	StarRating       *float64 `json:"star_rating,omitempty"`
	IsEditorChoice   bool     `json:"is_editor_choice"`
	OsTypeId         int      `json:"os_type_id"`
}

type UpdateApp struct {
	Name             string   `json:"name"`
	ShortDescription string   `json:"short_description"`
	IconUrl          string   `json:"icon_url"`
	DownloadUrl      string   `json:"download_url"`
	StarRating       *float64 `json:"star_rating,omitempty"`
	IsEditorChoice   bool     `json:"is_editor_choice"`
	OsTypeId         int      `json:"os_type_id"`
}
