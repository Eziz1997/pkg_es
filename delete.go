package pkg_es

import "fmt"

// Delete — удаляет документ из Elasticsearch по ID.
// Возвращает nil, если удаление успешно или документ не найден.
func (es *ESClient) Delete(id string) error {
	fmt.Println("🗑 Удаляем документ ID:", id)

	res, err := es.Client.Delete(index, id)
	if err != nil {
		return fmt.Errorf("ошибка при удалении: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == 404 {
		fmt.Println("⚠️ Документ не найден — возможно, он уже был удалён.")
		return nil
	}

	if res.IsError() {
		return fmt.Errorf("❌ Elasticsearch вернул ошибку: %s", res.String())
	}

	fmt.Println("✅ Документ успешно удалён:", id)
	return nil
}
