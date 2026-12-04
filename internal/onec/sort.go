package onec

import (
	"fmt"
	"sort"
	"strings"
)

type SortColumn int

const (
	SortByName SortColumn = iota
	SortByStatus
	SortBySize
)

// statusWeight вычисляет приоритет состояния для сортировки (ERR > LCK > RUN > OK)
func (b *InfoBase) statusWeight() int {
	weight := 0
	if b.StatusERR {
		weight += 4
	}
	if b.StatusLCK {
		weight += 2
	}
	if b.StatusRUN {
		weight += 1
	}
	return weight
}

// Sort сортирует список баз по выбранной колонке и направлению
func (m *Manager) Sort(col SortColumn, asc bool) {
	sort.SliceStable(m.Bases, func(i, j int) bool {
		a, b := m.Bases[i], m.Bases[j]

		var less bool
		switch col {
		case SortByName:
			nameA := strings.ToLower(a.Name)
			nameB := strings.ToLower(b.Name)
			less = nameA < nameB

		case SortByStatus:
			wA, wB := a.statusWeight(), b.statusWeight()
			if wA != wB {
				less = wA < wB
			} else {
				// При одинаковом статусе сортируем по алфавиту
				less = strings.ToLower(a.Name) < strings.ToLower(b.Name)
			}

		case SortBySize:
			if a.CacheSize != b.CacheSize {
				less = a.CacheSize < b.CacheSize
			} else {
				less = strings.ToLower(a.Name) < strings.ToLower(b.Name)
			}
		}

		if asc {
			return less
		}
		return !less
	})
}

// FormatSize переводит байты в читаемый вид (KB, MB, GB)
func FormatSize(bytes int64) string {
	if bytes == 0 {
		return "0 B"
	}
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	suffixes := []byte{'K', 'M', 'G', 'T'}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), suffixes[exp])
}
