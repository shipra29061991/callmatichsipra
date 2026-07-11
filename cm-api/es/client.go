package es

import (
	"cm-api/utils"

	elasticsearch "github.com/elastic/go-elasticsearch/v8"
)

func NewClient(addresses []string, username, password string) (*elasticsearch.Client, error) {

	cfg := elasticsearch.Config{
		Addresses: addresses,
		Username:  username,
		Password:  password,
	}

	esClient, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, err
	}

	// Optional: ping ES to verify connection
	status, err := esClient.Info()
	utils.Logger.Info("Es status info", "status", status)
	if err != nil {
		return nil, err
	}

	return esClient, nil
}
