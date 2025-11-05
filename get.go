package pkg_es

import (
	"encoding/json"
	"fmt"
)

// Get — получает документ по ID.
func (es *ESClient) Get(id string) (AppInfo, error) {
	var app AppInfo
	fmt.Println("Get ID: " + id)

	res, err := es.Client.Get(index, id)
	if err != nil {
		return app, fmt.Errorf("ошибка получения документа: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return app, fmt.Errorf("документ не найден: %s", res.String())
	}

	var body struct {
		Source AppInfo `json:"_source"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return app, fmt.Errorf("ошибка декодирования JSON: %w", err)
	}

	return body.Source, nil
}
