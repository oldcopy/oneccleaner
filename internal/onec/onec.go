package onec

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"

	"golang.org/x/text/encoding/charmap"
)

// BaseType определяет тип подключения к информационной базе
type BaseType int

const (
	TypeUnknown BaseType = iota
	TypeFile             // File="..." -> Иконка папки
	TypeServer           // Srvr="..." -> Иконка сервера
	TypeWeb              // ws="..."   -> Иконка веб/глобуса (WS)
)

// InfoBase хранит всю информацию и текущие статусы конкретной базы
type InfoBase struct {
	Name       string
	ID         string // GUID базы
	Type       BaseType
	ConnectRaw string
	FilePath   string // Только для TypeFile
	IsNetwork  bool   // Начинается ли путь с \\

	// Наличие и размер кэша
	HasLocal         bool
	HasRoaming       bool
	CacheSize        int64 // Суммарный размер кэша (Local + Roaming) в байтах
	LocalCachePath   string
	RoamingCachePath string

	// Флаги для колонки из 3 иконок статусов
	StatusRUN bool // База открыта в данный момент
	StatusLCK bool // Заблокирована (1Cv8.1CL или 1Cv8.cdn без активного процесса)
	StatusERR bool // Ошибка (не найден 1Cv8.1CD или неверная строка подключения)

	// Детализация блокировок для кнопки "Разблокировать"
	Has1CL bool
	HasCDN bool
}

// Manager управляет путями 1С и списком баз
type Manager struct {
	IBasesPath  string
	Local1Cv8   string
	Roaming1Cv8 string
	Bases       []*InfoBase

	mu        sync.RWMutex
	stopChan  chan struct{}
	onUpdated func()
}

var (
	reFile = regexp.MustCompile(`(?i)File\s*=\s*"([^"]+)"`)
	reSrvr = regexp.MustCompile(`(?i)Srvr\s*=\s*"([^"]+)"`)
	reWS   = regexp.MustCompile(`(?i)ws\s*=\s*"([^"]+)"`)
)

// NewManager инициализирует пути к конфигурационным папкам 1С
func NewManager() (*Manager, error) {
	appData := os.Getenv("APPDATA")
	localAppData := os.Getenv("LOCALAPPDATA")
	if appData == "" || localAppData == "" {
		return nil, errors.New("не удалось определить переменные среды APPDATA / LOCALAPPDATA")
	}

	ibasesPath := filepath.Join(appData, "1C", "1CEStart", "ibases.v8i")
	if _, err := os.Stat(ibasesPath); os.IsNotExist(err) {
		return nil, errors.New("файл списка баз ibases.v8i не найден (1С не установлена)")
	}

	// Проверяем 1cv8 или 1Cv82
	subFolder := "1cv8"
	p1 := filepath.Join(appData, "1C", "1cv8", "1cv8strt.pfl")
	p2 := filepath.Join(appData, "1C", "1Cv82", "1cv8strt.pfl")
	if _, err := os.Stat(p1); err == nil {
		subFolder = "1cv8"
	} else if _, err := os.Stat(p2); err == nil {
		subFolder = "1Cv82"
	}

	return &Manager{
		IBasesPath:  ibasesPath,
		Local1Cv8:   filepath.Join(localAppData, "1C", subFolder),
		Roaming1Cv8: filepath.Join(appData, "1C", subFolder),
	}, nil
}

// SetOnUpdated задает колбэк, вызываемый после завершения цикла обновления статусов (например, window.Invalidate)
func (m *Manager) SetOnUpdated(fn func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onUpdated = fn
}

// LoadBases читает ibases.v8i и параллельно проверяет статусы всех баз
func (m *Manager) LoadBases() error {
	data, err := os.ReadFile(m.IBasesPath)
	if err != nil {
		return err
	}
	// Обязательно убираем UTF-8 BOM, который 1С ставит в начале файла
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	scanner := bufio.NewScanner(bytes.NewReader(data))
	var parsed []*InfoBase
	var current *InfoBase

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}

		// Начало новой секции [Имя Базы]
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			if current != nil && current.ConnectRaw != "" {
				parsed = append(parsed, current)
			}
			current = &InfoBase{
				Name: line[1 : len(line)-1],
			}
			continue
		}

		if current == nil {
			continue
		}

		// Разбор Ключ=Значение
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		switch strings.ToLower(key) {
		case "connect":
			current.ConnectRaw = val
			m.parseConnectString(current, val)
		case "id":
			current.ID = val
		}
	}
	// Добавляем последнюю секцию, если это база, а не папка-группа
	if current != nil && current.ConnectRaw != "" {
		parsed = append(parsed, current)
	}

	// Параллельно проверяем файловую систему и статусы
	var wg sync.WaitGroup
	for _, b := range parsed {
		wg.Add(1)
		go func(base *InfoBase) {
			defer wg.Done()
			m.RefreshBaseStatus(base)
		}(b)
	}
	wg.Wait()

	m.mu.Lock()
	m.Bases = parsed
	cb := m.onUpdated
	m.mu.Unlock()

	if cb != nil {
		cb()
	}
	return nil
}

// parseConnectString определяет тип базы: File, Server (SRV) или Web (WS)
func (m *Manager) parseConnectString(base *InfoBase, conn string) {
	if match := reFile.FindStringSubmatch(conn); len(match) > 1 {
		base.Type = TypeFile
		base.FilePath = filepath.Clean(match[1])
		base.IsNetwork = strings.HasPrefix(base.FilePath, `\\`)
	} else if reSrvr.MatchString(conn) {
		base.Type = TypeServer
	} else if reWS.MatchString(conn) {
		base.Type = TypeWeb
	} else {
		base.Type = TypeUnknown
		base.StatusERR = true
	}
}

// RefreshBaseStatus проверяет кэш и флаги RUN, LCK, ERR для одной базы без сброса текущих флагов до завершения проверки
func (m *Manager) RefreshBaseStatus(base *InfoBase) {
	// Читаем неизменяемые параметры базы
	m.mu.RLock()
	baseID := base.ID
	baseType := base.Type
	baseName := base.Name
	filePath := base.FilePath
	localRoot := m.Local1Cv8
	roamingRoot := m.Roaming1Cv8
	m.mu.RUnlock()

	// Локальные переменные для накопления нового состояния
	var (
		statusRUN   bool
		statusLCK   bool
		statusERR   bool
		cacheSize   int64
		hasLocal    bool
		hasRoaming  bool
		has1CL      bool
		hasCDN      bool
		localPath   string
		roamingPath string
	)

	// 1. Проверяем папки кэша по GUID
	if baseID != "" {
		localPath = filepath.Join(localRoot, baseID)
		roamingPath = filepath.Join(roamingRoot, baseID)

		if info, err := os.Stat(localPath); err == nil && info.IsDir() {
			hasLocal = true
			cacheSize += dirSize(localPath)
		}

		if info, err := os.Stat(roamingPath); err == nil && info.IsDir() {
			hasRoaming = true
			cacheSize += dirSize(roamingPath)
		}
	}

	// 2. Дополнительные проверки для файловых баз (1CD, 1CL, CDN)
	switch baseType {
	case TypeFile:
		cdPath := filepath.Join(filePath, "1Cv8.1CD")
		if _, err := os.Stat(cdPath); os.IsNotExist(err) {
			statusERR = true
		} else {
			_, errCL := os.Stat(filepath.Join(filePath, "1Cv8.1CL"))
			has1CL = (errCL == nil)

			_, errCDN := os.Stat(filepath.Join(filePath, "1Cv8.cdn"))
			hasCDN = (errCDN == nil)
		}
	case TypeUnknown:
		statusERR = true
	}

	// 3. Проверяем, запущена ли база (если нет критической ошибки)
	if !statusERR {
		if isDBRunning(baseName, filePath) {
			statusRUN = true
			statusLCK = false // RUN всегда приоритетнее LCK
		} else if has1CL || hasCDN {
			// Файл блокировки есть, но активного процесса 1С нет — остаточная блокировка
			statusLCK = true
		}
	}

	// 4. Атомарно обновляем структуру под блокировкой, исключая "мигание" в UI
	m.mu.Lock()
	base.LocalCachePath = localPath
	base.RoamingCachePath = roamingPath
	base.HasLocal = hasLocal
	base.HasRoaming = hasRoaming
	base.CacheSize = cacheSize
	base.Has1CL = has1CL
	base.HasCDN = hasCDN
	base.StatusRUN = statusRUN
	base.StatusLCK = statusLCK
	base.StatusERR = statusERR
	m.mu.Unlock()
}

// GetBaseSnapshot возвращает потокобезопасную копию данных базы для отрисовки в UI
func (m *Manager) GetBaseSnapshot(base *InfoBase) InfoBase {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return *base
}

// dirSize считает размер директории
func dirSize(dir string) int64 {
	var size int64
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			size += info.Size()
		}
		return nil
	})
	return size
}

// processCache кэширует список процессов 1С на 2 секунды
type processCache struct {
	dbMap     map[string]int // dbName -> PID
	pathMap   map[string]int // filePath -> PID
	updatedAt time.Time
}

const procCacheTTL = 2 * time.Second

var (
	procCache   *processCache
	procCacheMu sync.Mutex
)

// decodeWindowsOutput корректно декодирует вывод wmic (UTF-16LE или CP866/UTF-8)
func decodeWindowsOutput(raw []byte) string {
	// Проверка на UTF-16LE BOM (0xFF, 0xFE)
	if len(raw) >= 2 && raw[0] == 0xFF && raw[1] == 0xFE {
		u16 := make([]uint16, (len(raw)-2)/2)
		for i := range u16 {
			u16[i] = binary.LittleEndian.Uint16(raw[2+i*2 : 4+i*2])
		}
		return string(utf16.Decode(u16))
	}
	if decoded, err := charmap.CodePage866.NewDecoder().Bytes(raw); err == nil {
		return string(decoded)
	}
	return string(raw)
}

// extractQuotedArg извлекает значение аргумента вида /Prefix"значение"
func extractQuotedArg(cmdLine, prefix string) (string, bool) {
	idx := strings.Index(cmdLine, prefix)
	if idx == -1 {
		return "", false
	}
	rest := cmdLine[idx+len(prefix):]
	endIdx := strings.Index(rest, "\"")
	if endIdx == -1 {
		return "", false
	}
	return rest[:endIdx], true
}

// getProcessCache возвращает кэш процессов 1С одним быстрым вызовом WMIC
func getProcessCache() *processCache {
	procCacheMu.Lock()
	defer procCacheMu.Unlock()

	now := time.Now()
	if procCache != nil && now.Sub(procCache.updatedAt) < procCacheTTL {
		return procCache
	}

	cache := &processCache{
		dbMap:   make(map[string]int),
		pathMap: make(map[string]int),
	}

	// Получаем все процессы 1С и их CommandLine за один вызов без порождения лишних cmd.exe
	cmd := exec.Command("wmic", "process", "where", "name='1cv8.exe' or name='1cv8c.exe'", "get", "ProcessId,CommandLine", "/format:list")
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	out, err := cmd.Output()
	if err == nil {
		text := decodeWindowsOutput(out)
		var currentCmd string
		var currentPID int

		flushRecord := func() {
			if currentCmd == "" || currentPID == 0 {
				return
			}
			// Для серверных/веб баз: /IBName"..."
			if dbName, ok := extractQuotedArg(currentCmd, `/IBName"`); ok && dbName != "" {
				cache.dbMap[dbName] = currentPID
			}
			// Для файловых баз: /Path"..."
			if pathVal, ok := extractQuotedArg(currentCmd, `/Path"`); ok && pathVal != "" {
				cache.pathMap[pathVal] = currentPID
				cache.pathMap[filepath.Clean(pathVal)] = currentPID
			}
			// Для файловых баз: /F"..."
			if filePath, ok := extractQuotedArg(currentCmd, `/F"`); ok && filePath != "" {
				cache.pathMap[filePath] = currentPID
				cache.pathMap[filepath.Clean(filePath)] = currentPID
			}
			currentCmd = ""
			currentPID = 0
		}

		for _, line := range strings.Split(text, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				flushRecord()
				continue
			}
			if strings.HasPrefix(line, "CommandLine=") {
				currentCmd = strings.TrimPrefix(line, "CommandLine=")
			} else if strings.HasPrefix(line, "ProcessId=") {
				pidStr := strings.TrimPrefix(line, "ProcessId=")
				if pid, err := strconv.Atoi(strings.TrimSpace(pidStr)); err == nil {
					currentPID = pid
				}
			}
		}
		flushRecord()
	}

	cache.updatedAt = time.Now()
	procCache = cache
	return cache
}

// isDBRunning проверяет, запущена ли база (по кэшу процессов)
func isDBRunning(baseName string, filePath string) bool {
	cache := getProcessCache()

	if _, ok := cache.dbMap[baseName]; ok {
		return true
	}

	if filePath != "" {
		if _, ok := cache.pathMap[filePath]; ok {
			return true
		}
		cleanPath := filepath.Clean(filePath)
		if _, ok := cache.pathMap[cleanPath]; ok {
			return true
		}
	}

	return false
}

// StartAutoRefresh запускает периодическое обновление статусов баз
func (m *Manager) StartAutoRefresh(interval time.Duration) {
	m.mu.Lock()
	if m.stopChan != nil {
		m.mu.Unlock()
		return
	}
	stopCh := make(chan struct{})
	m.stopChan = stopCh
	m.mu.Unlock()

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				m.RefreshAllStatuses()
			case <-stopCh:
				return
			}
		}
	}()
}

// StopAutoRefresh останавливает автообновление
func (m *Manager) StopAutoRefresh() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stopChan != nil {
		close(m.stopChan)
		m.stopChan = nil
	}
}

// RefreshAllStatuses обновляет статусы всех баз и уведомляет UI по завершении
func (m *Manager) RefreshAllStatuses() {
	m.mu.RLock()
	bases := make([]*InfoBase, len(m.Bases))
	copy(bases, m.Bases)
	m.mu.RUnlock()

	// Прогреваем кэш процессов один раз перед параллельным обходом баз
	_ = getProcessCache()

	var wg sync.WaitGroup
	for _, b := range bases {
		wg.Add(1)
		go func(base *InfoBase) {
			defer wg.Done()
			m.RefreshBaseStatus(base)
		}(b)
	}
	wg.Wait()

	m.mu.RLock()
	cb := m.onUpdated
	m.mu.RUnlock()
	if cb != nil {
		cb()
	}
}
