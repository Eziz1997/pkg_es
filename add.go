package pkg_es

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/gosimple/slug"
	"strconv"
)

// Add — добавляет документ в индекс.
func (es *ESClient) Add(app AddApp) error {
	type safeApp struct {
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

	slugStr := slug.Make(app.Name)

	doc := safeApp{
		ID:               app.ID,
		Name:             app.Name,
		ShortDescription: app.ShortDescription,
		IconUrl:          app.IconUrl,
		DownloadUrl:      app.DownloadUrl,
		StarRating:       app.StarRating,
		IsEditorChoice:   app.IsEditorChoice,
		OsTypeId:         app.OsTypeId,
		Slug:             slugStr,
		SlugNgram:        slugStr,
	}

	body, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("ошибка сериализации документа: %w", err)
	}

	res, err := es.Client.Index(index, bytes.NewReader(body), es.Client.Index.WithDocumentID(strconv.Itoa(app.ID)))
	if err != nil {
		fmt.Println("❌ Error indexing document:", err)
		return fmt.Errorf("ошибка добавления документа: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		fmt.Println("❌ Elasticsearch returned error:", res.String())
		return fmt.Errorf("ошибка при добавлении: %s", res.String())
	}
	fmt.Println("✅ app added:", app.Name)

	return nil
}
