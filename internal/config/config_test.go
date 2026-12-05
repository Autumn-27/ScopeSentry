package config

import "testing"

func TestGetMongoURIWithoutCredentials(t *testing.T) {
	original := GlobalConfig.MongoDB
	t.Cleanup(func() { GlobalConfig.MongoDB = original })

	GlobalConfig.MongoDB = MongoDBConfig{
		IP:   "127.0.0.1",
		Port: 27017,
	}

	if got, want := GetMongoURI(), "127.0.0.1:27017"; got != want {
		t.Fatalf("GetMongoURI() = %q, want %q", got, want)
	}
}

func TestGetMongoURIWithCredentials(t *testing.T) {
	original := GlobalConfig.MongoDB
	t.Cleanup(func() { GlobalConfig.MongoDB = original })

	GlobalConfig.MongoDB = MongoDBConfig{
		IP:       "mongo.internal",
		Port:     27018,
		Username: "scanner",
		Password: "secret",
	}

	if got, want := GetMongoURI(), "mongodb://scanner:secret@mongo.internal:27018"; got != want {
		t.Fatalf("GetMongoURI() = %q, want %q", got, want)
	}
}
