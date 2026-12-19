package storage

import "context"

// FileChange описывает изменение файла
type FileChange struct {
	Path    string
	Content []byte
	Action  string // "modified", "deleted", "added"
}

// Provider интерфейс для внешних хранилищ
type Provider interface {
	// Pull скачивает изменения и возвращает список измененных файлов
	Pull(ctx context.Context, config map[string]interface{}) ([]FileChange, error)
	
	// Push загружает изменения обратно
	Push(ctx context.Context, config map[string]interface{}, changes []FileChange) error
	
	// GetDiff сравнивает локальную и удаленную версии
	GetDiff(ctx context.Context, localContent []byte, remotePath string, config map[string]interface{}) (bool, error)
}