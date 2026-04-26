package sessionlog

import (
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, SetDB(db))
	require.NoError(t, AutoMigrate())
	t.Cleanup(func() {
		_ = SetDB(nil)
	})
	return db
}

func TestSetTargetEnablesAndDisablesUserCapture(t *testing.T) {
	setupTestDB(t)

	enabled, err := IsEnabled(42)
	require.NoError(t, err)
	require.False(t, enabled)

	require.NoError(t, SetTarget(SetTargetParams{
		UserID:       42,
		Enabled:      true,
		MaxBodyBytes: 4096,
		CreatedBy:    1,
	}))

	enabled, err = IsEnabled(42)
	require.NoError(t, err)
	require.True(t, enabled)

	require.NoError(t, DeleteTarget(42))

	enabled, err = IsEnabled(42)
	require.NoError(t, err)
	require.False(t, enabled)
}

func TestCaptureRequestStoresRawBodyWithoutSemanticRedaction(t *testing.T) {
	setupTestDB(t)
	require.NoError(t, SetTarget(SetTargetParams{
		UserID:       7,
		Enabled:      true,
		MaxBodyBytes: 2048,
		CreatedBy:    1,
	}))

	body := []byte(`{"model":"gpt-test","company_api_key":"sk-company-secret","messages":[{"role":"user","content":"debug"}]}`)
	err := CaptureRequest(CaptureRequestParams{
		RequestID:   "req-1",
		UserID:      7,
		Username:    "alice",
		TokenID:     3,
		TokenName:   "prod-token",
		Method:      "POST",
		Path:        "/v1/chat/completions",
		RelayFormat: "openai",
		ModelName:   "gpt-test",
		Group:       "default",
		ContentType: "application/json",
		Body:        body,
		CapturedAt:  time.Unix(1700000000, 0),
	})
	require.NoError(t, err)

	logs, total, err := ListRequestLogs(ListRequestLogsParams{
		UserID:   7,
		Page:     1,
		PageSize: 20,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, logs, 1)
	require.Contains(t, logs[0].RequestBody, "company_api_key")
	require.Contains(t, logs[0].RequestBody, "sk-company-secret")
	require.False(t, logs[0].Truncated)
	require.Equal(t, int64(len(body)), logs[0].RequestBodySize)
}

func TestCaptureRequestTruncatesOversizedBody(t *testing.T) {
	setupTestDB(t)
	require.NoError(t, SetTarget(SetTargetParams{
		UserID:       9,
		Enabled:      true,
		MaxBodyBytes: 5,
		CreatedBy:    1,
	}))

	err := CaptureRequest(CaptureRequestParams{
		RequestID: "req-2",
		UserID:    9,
		Body:      []byte("0123456789"),
	})
	require.NoError(t, err)

	logs, total, err := ListRequestLogs(ListRequestLogsParams{
		UserID:   9,
		Page:     1,
		PageSize: 20,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Equal(t, "01234", logs[0].RequestBody)
	require.True(t, logs[0].Truncated)
	require.Equal(t, int64(10), logs[0].RequestBodySize)
	require.NotEmpty(t, logs[0].RequestBodySha256)
}
