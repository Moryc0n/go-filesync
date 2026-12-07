package scanner

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
)

type Entry struct {
	Path   string
	Size   int64
	SHA256 string
	Error  string // причина ошибки
}

type ScanMode int

const (
	ErrSkip ScanMode = iota // сохранить ошибку и продолжить
	ErrStop                 // остановиться на 1й ошибке
)

func Scan(root string, mode ScanMode) ([]Entry, error) {
	var entries []Entry

	toManifestPath := func(path string) string {
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return filepath.ToSlash(path)
		}
		return filepath.ToSlash(relative)
	}

	// записать ошибочный файл
	addError := func(path string, scanErr error) {
		entries = append(entries, Entry{
			Path:  toManifestPath(path),
			Error: scanErr.Error(),
		})
	}

	// проверяем по ошибкам
	err := filepath.WalkDir(root, func(
		path string,
		dirEntry os.DirEntry,
		walkErr error,
	) error {
		// возвращаем ошибку если режим остановки
		if walkErr != nil {
			if mode == ErrStop {
				return walkErr
			}

			addError(path, walkErr)
			return nil
		}

		// папку только обходим, не добавляем в список файлов
		if dirEntry.IsDir() {
			if dirEntry.Name() == ".git" || dirEntry.Name() == ".filesync" {
				return filepath.SkipDir
			}
			return nil
		}

		// информация о файле (берём объект infoErr при неудаче)
		info, infoErr := dirEntry.Info()
		if infoErr != nil {
			if mode == ErrStop {
				return infoErr
			}

			addError(path, infoErr)
			return nil
		}

		// открываем файл и читаем sha256
		file, openErr := os.Open(path)
		if openErr != nil {
			if mode == ErrStop {
				return openErr
			}

			addError(path, openErr)
			return nil
		}

		hash := sha256.New()
		_, copyErr := io.Copy(hash, file)
		closeErr := file.Close()

		if copyErr != nil {
			if mode == ErrStop {
				return copyErr
			}

			addError(path, copyErr)
			return nil
		}

		if closeErr != nil {
			if mode == ErrStop {
				return closeErr
			}

			addError(path, closeErr)
			return nil
		}

		// добавляем безошибочную запись в динамич. список
		entries = append(entries, Entry{
			Path:   toManifestPath(path),
			Size:   info.Size(),
			SHA256: hex.EncodeToString(hash.Sum(nil)),
		})

		return nil
	})

	return entries, err
}
