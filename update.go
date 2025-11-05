package pkg_es

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Update — обновляет документ по ID.
func (es *ESClient) Update(id string, app UpdateApp) error {
	// Проверяем, что ID не пустой
	if id == "" {
		return fmt.Errorf("ID не может быть пустым")
	}

	// Преобразуем данные в JSON
	data, err := json.Marshal(app)
	if err != nil {
		return fmt.Errorf("ошибка сериализации данных: %w", err)
	}

	// Обновляем документ (через partial update)
	reqBody := fmt.Sprintf(`{"doc": %s}`, data)

	res, err := es.Client.Update(
		index, // имя индекса
		id,    // ID документа
		strings.NewReader(reqBody),
		es.Client.Update.WithRefresh("true"), // обновить индекс сразу
	)
	if err != nil {
		return fmt.Errorf("ошибка запроса в Elasticsearch: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("ошибка обновления документа: %s", res.String())
	}

	fmt.Printf("✅ Документ с ID=%s успешно обновлён\n", id)
	return nil
}
