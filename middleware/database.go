package middleware

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoOptions struct {
	AuthType  string
	URI       string
	Database  string
	TLSCAFile string
}

func ConnectDB(ctx context.Context, config MongoOptions) (*mongo.Database, error) {
	authType := strings.ToLower(strings.TrimSpace(config.AuthType))
	if authType != "development" && authType != "production" && authType != "staging" && authType != "cloud" {
		return nil, fmt.Errorf("authentication type is required")
	}
	clientOptions := options.Client().ApplyURI(config.URI).
		SetMaxPoolSize(50000).
		SetConnectTimeout(60 * time.Second).
		SetSocketTimeout(60 * time.Second).
		SetServerSelectionTimeout(60 * time.Second)
	if authType == "cloud" && config.TLSCAFile != "" {
		certificate, err := os.ReadFile(config.TLSCAFile)
		if err != nil {
			return nil, err
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(certificate) {
			return nil, fmt.Errorf("could not load MongoDB CA certificate")
		}
		clientOptions.SetTLSConfig(&tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12})
	}
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	return client.Database(config.Database), nil
}

func GetModel(database *mongo.Database, name string) *mongo.Collection {
	return database.Collection(strings.ToLower(name))
}
