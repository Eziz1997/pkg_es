package pkg_es

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gosimple/slug"
	"strings"
)

// Search — выполняет продвинутый поиск по названию и slug.
func (es *ESClient) Search(text string, from, size int, osTypeID int) ([]App, error) {
	slugify := slug.Make(text) // трансліт (магическ → magichesk)

	query := fmt.Sprintf(`{
		"query": {
			"bool": {
				"must": [
					{ "term": { "os_type_id": %d } }
				],
				"should": [
					{
						"multi_match": {
							"query": "%[2]s",
							"fields": ["name^3", "short_description"],
							"fuzziness": "AUTO"
						}
					},
					{
						"multi_match": {
							"query": "%[3]s",
							"fields": ["slug_ngram^2"],
							"fuzziness": "AUTO"
						}
					},
					{
						"wildcard": {
							"slug_ngram": {
								"value": "*%[3]s*"
							}
						}
					},
					{
						"match_phrase_prefix": {
							"slug_ngram": {
								"query": "%[3]s"
							}
						}
					},
					{
						"fuzzy": {
							"slug_ngram": {
								"value": "%[3]s",
								"fuzziness": "AUTO"
							}
						}
					}
				],
				"minimum_should_match": 1
			}
		},
		"from": %d,
		"size": %d
	}`, osTypeID, text, slugify, from, size)

	res, err := es.Client.Search(
		es.Client.Search.WithContext(context.Background()),
		es.Client.Search.WithIndex(index),
		es.Client.Search.WithBody(strings.NewReader(query)),
		es.Client.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return nil, fmt.Errorf("ошибка поиска: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("ошибка при поиске: %s", res.String())
	}

	var result map[string]any
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	hits, ok := result["hits"].(map[string]any)["hits"].([]any)
	if !ok {
		return nil, nil
	}

	apps := make([]App, 0, len(hits))
	for _, hit := range hits {
		source := hit.(map[string]any)["_source"].(map[string]any)

		var starRating *float64
		if v, ok := source["star_rating"].(float64); ok {
			starRating = &v
		}

		app := App{
			ID:               int(source["id"].(float64)),
			Name:             fmt.Sprintf("%v", source["name"]),
			ShortDescription: fmt.Sprintf("%v", source["short_description"]),
			IconUrl:          fmt.Sprintf("%v", source["icon_url"]),
			DownloadUrl:      fmt.Sprintf("%v", source["download_url"]),
			StarRating:       starRating,
			IsEditorChoice:   source["is_editor_choice"].(bool),
		}
		apps = append(apps, app)
	}

	return apps, nil
}
