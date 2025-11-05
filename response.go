package pkg_es

type App struct {
	ID               int      `json:"id"`
	Name             string   `json:"name"`
	ShortDescription string   `json:"short_description"`
	IconUrl          string   `json:"icon_url"`
	DownloadUrl      string   `json:"download_url"`
	StarRating       *float64 `json:"star_rating,omitempty"`
	IsEditorChoice   bool     `json:"is_editor_choice"`
	OsTypeId         int      `json:"os_type_id"`
}

type AppInfo struct {
	ID               int      `json:"id"`
	Name             string   `json:"name"`
	ShortDescription string   `json:"short_description"`
	IconUrl          string   `json:"icon_url"`
	DownloadUrl      string   `json:"download_url"`
	StarRating       *float64 `json:"star_rating,omitempty"`
	IsEditorChoice   bool     `json:"is_editor_choice"`
	OsTypeId         int      `json:"os_type_id"`
	Slug             string   `json:"slug"`
	SlugNgram        string   `json:"slug_ngram"`
}
