package pkg_es

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

func (es *ESClient) GetApps() ([]AppInfo, error) {
	query := `{"query":{"match_all":{}}}`

	res, err := es.Client.Search(
		es.Client.Search.WithContext(context.Background()),
		es.Client.Search.WithIndex(index),
		es.Client.Search.WithBody(strings.NewReader(query)),
		es.Client.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.IsError() {
		return nil, fmt.Errorf("get error: %s", res.String())
	}

	var rBody map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&rBody); err != nil {
		return nil, err
	}

	hitsMap, ok := rBody["hits"].(map[string]interface{})
	if !ok {
		return []AppInfo{}, nil
	}

	hitsData, ok := hitsMap["hits"].([]interface{})
	if !ok {
		return []AppInfo{}, nil
	}

	apps := make([]AppInfo, 0, len(hitsData))

	for _, h := range hitsData {
		hit, ok := h.(map[string]interface{})
		if !ok {
			continue
		}
		src, ok := hit["_source"].(map[string]interface{})
		if !ok {
			continue
		}
		var starRating *float64
		if v, ok := src["star_rating"].(float64); ok {
			starRating = &v
		}
		app := AppInfo{
			ID:               int(src["id"].(float64)), // берем id из Elasticsearch
			Name:             fmt.Sprintf("%v", src["name"]),
			ShortDescription: fmt.Sprintf("%v", src["short_description"]),
			IconUrl:          fmt.Sprintf("%v", src["icon_url"]),
			DownloadUrl:      fmt.Sprintf("%v", src["download_url"]),
			StarRating:       starRating,
			IsEditorChoice:   src["is_editor_choice"].(bool),
			Slug:             fmt.Sprintf("%v", src["slug"]),
			SlugNgram:        fmt.Sprintf("%v", src["slug_ngram"]),
		}
		apps = append(apps, app)
	}
	return apps, nil
}
