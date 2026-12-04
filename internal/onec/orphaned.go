package onec

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Регулярное выражение для проверки, что имя папки — это именно GUID базы 1С
var reGUID = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// OrphanedCache хранит информацию об осиротевшем кэше
type OrphanedCache struct {
	Path    string // Полный путь к папке
	Size    int64  // Размер в байтах
	IsLocal bool   // Local или Roaming
}

// FindOrphanedCaches находит папки кэша (по GUID), не связанные ни с одной базой из ibases.v8i
func (m *Manager) FindOrphanedCaches() ([]OrphanedCache, error) {
	// 1. Собираем все GUID из ibases.v8i в нижнем регистре
	guids := make(map[string]bool)
	data, err := os.ReadFile(m.IBasesPath)
	if err != nil {
		return nil, err
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "[") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 && strings.EqualFold(strings.TrimSpace(parts[0]), "id") {
			id := strings.ToLower(strings.TrimSpace(parts[1]))
			if id != "" {
				guids[id] = true
			}
		}
	}

	// 2. Проходим по папкам Local и Roaming
	var orphaned []OrphanedCache

	for _, baseDir := range []struct {
		dir   string
		local bool
	}{
		{m.Local1Cv8, true},
		{m.Roaming1Cv8, false},
	} {
		entries, err := os.ReadDir(baseDir.dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			folderName := entry.Name()

			// Игнорируем служебные папки 1С (ExtCompT, dumps, logs и т.д.) — проверяем только GUID!
			if !reGUID.MatchString(folderName) {
				continue
			}

			// Проверяем, есть ли GUID в списке активных баз (без учета регистра)
			if guids[strings.ToLower(folderName)] {
				continue
			}

			fullPath := filepath.Join(baseDir.dir, folderName)
			size := dirSize(fullPath)
			orphaned = append(orphaned, OrphanedCache{
				Path:    fullPath,
				Size:    size,
				IsLocal: baseDir.local,
			})
		}
	}

	return orphaned, nil
}

// DeleteOrphanedCaches удаляет найденные осиротевшие кэши, не прерываясь при ошибке в одной из папок
func (m *Manager) DeleteOrphanedCaches(orphaned []OrphanedCache) error {
	var lastErr error
	for _, o := range orphaned {
		if err := os.RemoveAll(o.Path); err != nil {
			lastErr = err
		}
	}
	return lastErr
}
