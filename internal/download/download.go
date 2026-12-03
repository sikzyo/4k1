// Package download is for manage file download
package download

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
)

const baseURL = "https://raw.githubusercontent.com/sikzyo/4k1/main/config"

func DownloadFile(filePath, url string) error {
	dir := filepath.Dir(filePath)
	err := os.MkdirAll(dir, 0o755)
	if err != nil {
		return fmt.Errorf("no se puede crear la carpeta: %v", err)
	}

	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("error al realizar la petición HTTP: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("error al descargar: %v", resp.Status)
	}

	file, err := os.CreateTemp(dir, ".download-*")
	if err != nil {
		return fmt.Errorf("error al crear archivo temporal: %w", err)
	}

	tempPath := file.Name()
	defer os.Remove(tempPath)

	_, copyErr := io.Copy(file, resp.Body)
	closeErr := file.Close()

	if copyErr != nil {
		return fmt.Errorf("error al guardar el archivo: %w", copyErr)
	}

	if closeErr != nil {
		return fmt.Errorf("error al cerrar el archivo: %w", copyErr)
	}

	return os.Rename(tempPath, filePath)
}

func SetDownloadURL(routes ...string) (string, error) {
	endPoint, err := url.JoinPath(baseURL, routes...)
	if err != nil {
		return "", fmt.Errorf("no se pudo generar la URL: %v", err)
	}
	return endPoint, nil
}
