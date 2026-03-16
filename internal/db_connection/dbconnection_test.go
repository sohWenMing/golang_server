package dbconnection

import (
	"testing"
)

func TestDBConnection(t *testing.T) {
	// for testing purposes, use dev.env environment file
	// for actual container builds, we would end up using container.env
	dbSettings, err := LoadTestDBSettings("../../dev.env")

	dbconn, err := GetDBConn(dbSettings)
	if dbconn != nil {
		defer dbconn.Close()
	}
	if err != nil {
		t.Errorf("didn't expect error, got %v\n", err)
	}
}
