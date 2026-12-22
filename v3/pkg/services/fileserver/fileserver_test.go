package fileserver

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func get(service *FileserverService, path string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	service.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	return recorder
}

func TestUnconfigured(t *testing.T) {
	response := get(New(), "/anything")
	assert.Equal(t, http.StatusServiceUnavailable, response.Code)
	assert.Equal(t, "Fileserver service has not been configured yet\n", response.Body.String())
}

func TestServesRootAndReconfigures(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "sub"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(root, "hello.txt"), []byte("hello"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "sub", "index.html"), []byte("<p>index</p>"), 0o600))
	config := &Config{RootPath: root}
	service := NewWithConfig(config)
	config.RootPath = t.TempDir()

	response := get(service, "/hello.txt")
	assert.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, "hello", response.Body.String())
	assert.Equal(t, "<p>index</p>", get(service, "/sub/").Body.String())
	assert.Equal(t, http.StatusMovedPermanently, get(service, "/sub").Code)
	assert.Contains(t, get(service, "/").Body.String(), `<a href="hello.txt">hello.txt</a>`)
	assert.Equal(t, http.StatusNotFound, get(service, "/missing").Code)

	service.Configure(nil)
	assert.Equal(t, http.StatusServiceUnavailable, get(service, "/hello.txt").Code)
	assert.Equal(t, "github.com/wailsapp/wails/v3/services/fileserver", service.ServiceName())
}
