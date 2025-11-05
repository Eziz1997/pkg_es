package pkg_es

import (
	"crypto/tls"
	"github.com/elastic/go-elasticsearch/v8"
	"log"
	"net/http"
)

const (
	index = "apps"
)

// ESClient — структура клиента Elasticsearch.
type ESClient struct {
	Client *elasticsearch.Client
}

// NewESClient — создаёт подключение к Elasticsearch.
func NewESClient(cfg *ESConfig) *ESClient {
	es, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{cfg.Address},
		Username:  cfg.Username,
		Password:  cfg.Password,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true, // ⚠️ если у тебя self-signed SSL
			},
		},
	})
	if err != nil {
		log.Fatalf("Ошибка при создании клиента Elasticsearch: %v", err)
	}

	// Проверим подключение
	res, err := es.Info()
	if err != nil {
		log.Fatalf("❌ Ошибка при подключении к Elasticsearch: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		log.Fatalf("Elasticsearch вернул ошибку: %s", res.String())
	}
	log.Println("✅ Connected to Elasticsearch")

	return &ESClient{Client: es}
}
