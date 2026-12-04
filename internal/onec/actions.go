package onec

import (
	"os"
	"path/filepath"
)

// clearDir удаляет содержимое директории, но оставляет саму папку
// includeProfileFiles=true — удаляет все файлы, false — только подпапки
func clearDir(dir string, includeProfileFiles bool) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		fullPath := filepath.Join(dir, entry.Name())
		if includeProfileFiles {
			// Удаляем всё
			if err := os.RemoveAll(fullPath); err != nil {
				return err
			}
		} else {
			// Удаляем только подпапки
			if entry.IsDir() {
				if err := os.RemoveAll(fullPath); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// ClearRoamingCache — аналог Button1 (Очистить кеш ИБ)
func (m *Manager) ClearRoamingCache(base *InfoBase, includeProfileFiles bool) error {
	if base.ID == "" {
		return nil
	}
	target := filepath.Join(m.Roaming1Cv8, base.ID)
	err := clearDir(target, includeProfileFiles)
	m.RefreshBaseStatus(base)
	return err
}

// ClearLocalCache — аналог Button2 (Очистить кеш конфигурации ИБ)
func (m *Manager) ClearLocalCache(base *InfoBase, includeProfileFiles bool) error {
	if base.ID == "" {
		return nil
	}
	target := filepath.Join(m.Local1Cv8, base.ID)
	err := clearDir(target, includeProfileFiles)
	m.RefreshBaseStatus(base)
	return err
}

// ClearAllCache — аналог Button3 (Очистить весь кеш ИБ)
func (m *Manager) ClearAllCache(base *InfoBase, includeProfileFiles bool) error {
	err1 := m.ClearRoamingCache(base, includeProfileFiles)
	err2 := m.ClearLocalCache(base, includeProfileFiles)
	if err1 != nil {
		return err1
	}
	return err2
}

// UnlockFileBase — аналог Button4 (Разблокировка файловой базы)
func (m *Manager) UnlockFileBase(base *InfoBase) error {
	if base.Type != TypeFile || base.IsNetwork {
		return nil
	}
	filesToRemove := []string{"1Cv8.1CL", "1Cv8tmp.1CL", "1Cv8.cdn"}
	for _, fname := range filesToRemove {
		_ = os.Remove(filepath.Join(base.FilePath, fname))
	}
	m.RefreshBaseStatus(base)
	return nil
}
