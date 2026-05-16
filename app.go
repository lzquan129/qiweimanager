package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"qiweimanager/config"
	"qiweimanager/logger"
)

// App 应用程序结构体
type App struct {
	ctx        context.Context
	httpClient *HTTPClient
	logEntries []logger.LogEntry
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// 定义Windows API常量
const (
	PROCESS_QUERY_INFORMATION = 0x0400
	PROCESS_VM_READ           = 0x0010
)

// 检查企业微信进程是否存在
func (a *App) checkWxWorkProcessExists() bool {
	// 使用tasklist命令检查WXWork.exe进程
	cmd := exec.Command("tasklist", "/fi", "imagename eq WXWork.exe")
	output, err := cmd.CombinedOutput()
	if err == nil && strings.Contains(string(output), "WXWork.exe") {
		return true
	}
	return false

	// 以下是原有的Windows API检查代码，根据需求已删除
	// 主程序里不用检查企业微信进程
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.logEntries = make([]logger.LogEntry, 0, 100)
	globalLogger.Info("StarBot Pro application started successfully")
	a.AddLogEntry("StarBot", "info", "程序初始成功", 0)

	// 获取配置端口
	appConfig := config.GetGlobalConfig()
	port := 10001 // 默认端口
	if appConfig != nil && appConfig.CallbackConfig.HTTPPort != "" {
		if p, err := strconv.Atoi(appConfig.CallbackConfig.HTTPPort); err == nil {
			port = p
		}
	}

	// 初始化HTTP客户端
	a.httpClient = NewHTTPClient(a.ctx, port)
	a.AddLogEntry("System", "info", fmt.Sprintf("HTTP客户端初始化完成，端口: %d", port), 50)

	// 启动一个goroutine来确保辅助程序已经启动
	go func() {
		// 确保辅助程序已经启动
		globalLogger.Info("确保辅助程序已启动...")
		startHelperProgram()
	}()

	// 加载配置并发送到辅助程序
	/*config := config.GetGlobalConfig()
	if config != nil {
		callbackConfig := config.CallbackConfig

		// 构建配置数据
		configData := map[string]interface{}{
			"type": 10001, // 定义一个新的消息类型用于配置更新
			"data": callbackConfig,
		}

		// 转换为JSON
		jsonData, _ := json.Marshal(configData)

		// 发送配置到辅助程序
		a.SendWxWorkData(0, string(jsonData))
		a.AddLogEntry("Config", "info", "回调配置已加载并发送到辅助程序", 0)
	}*/
}

// HTTP模式下不需要IPC重连逻辑，已移除retryConnect函数

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// memoryStatusEx 结构体用于存储系统内存状态信息
type memoryStatusEx struct {
	cbSize                  uint32
	dwMemoryLoad            uint32
	ullTotalPhys            uint64 // in bytes
	ullAvailPhys            uint64
	ullTotalPageFile        uint64
	ullAvailPageFile        uint64
	ullTotalVirtual         uint64
	ullAvailVirtual         uint64
	ullAvailExtendedVirtual uint64
}

// GetCallbackConfig 获取当前的回调配置
func (a *App) GetCallbackConfig() interface{} {
	startTime := time.Now()
	startTimestamp := startTime.Format("2006-01-02 15:04:05.000")

	globalLogger.Info("[GetCallbackConfig] 开始获取配置 - 时间: %s", startTimestamp)

	// 获取全局配置
	appConfig := config.GetGlobalConfig()
	if appConfig != nil {
		globalLogger.Info("[GetCallbackConfig] 成功获取全局配置 - 配置路径: %s", appConfig)

		// 检查配置结构
		globalLogger.Info("[GetCallbackConfig] 配置结构详情:")
		globalLogger.Info("[GetCallbackConfig]   CallbackConfig: %+v", appConfig.CallbackConfig)
		globalLogger.Info("[GetCallbackConfig]   LastUpdated: %d", appConfig.LastUpdated)

		// 返回完整的配置对象，而不是仅CallbackConfig
		globalLogger.Info("[GetCallbackConfig] 返回完整配置对象 - 耗时: %d ms", time.Since(startTime).Milliseconds())
		return appConfig
	}

	// 如果全局配置不存在，返回默认配置
	globalLogger.Warn("[GetCallbackConfig] 全局配置不存在，使用默认配置")
	defaultConfig := config.NewDefaultConfig()
	globalLogger.Info("[GetCallbackConfig] 返回默认配置 - 耗时: %d ms", time.Since(startTime).Milliseconds())
	return defaultConfig
}

// SaveCallbackConfig 保存回调配置
func (a *App) SaveCallbackConfig(jsonData string) (bool, string) {
	// 记录进入请求的时间，用于计算耗时
	startTime := time.Now()
	startTimestamp := startTime.Format("2006-01-02 15:04:05.000")

	globalLogger.Info("[进入SaveCallbackConfig请求] 时间: %s, 数据: %s", startTimestamp, jsonData)

	// 解析JSON数据
	var callbackConfig config.CallbackConfig
	if err := json.Unmarshal([]byte(jsonData), &callbackConfig); err != nil {
		errorMsg := fmt.Sprintf("解析配置数据失败: %v", err)
		globalLogger.Error(errorMsg)
		a.AddLogEntry("Config", "error", errorMsg, time.Since(startTime).Milliseconds())
		return false, errorMsg
	}

	// 更新配置
	if err := config.UpdateCallbackConfig(callbackConfig); err != nil {
		errorMsg := fmt.Sprintf("保存配置失败: %v", err)
		globalLogger.Error(errorMsg)
		a.AddLogEntry("Config", "error", errorMsg, time.Since(startTime).Milliseconds())
		return false, errorMsg
	}

	return true, "success"
}

// GetSystemMemoryUsage returns the current system memory usage percentage
func (a *App) GetSystemMemoryUsage() float64 {
	// 加载Windows Kernel32.dll
	kernel := syscall.NewLazyDLL("Kernel32.dll")
	GlobalMemoryStatusEx := kernel.NewProc("GlobalMemoryStatusEx")

	// 创建内存状态结构体并设置大小
	var memInfo memoryStatusEx
	memInfo.cbSize = uint32(unsafe.Sizeof(memInfo))

	// 调用Windows API获取内存信息
	mem, _, err := GlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&memInfo)))
	if mem == 0 {
		globalLogger.Error("Error getting system memory info: %v", err)
		return 0
	}

	// 计算系统内存使用率
	// Windows API已经直接提供了内存使用率百分比(dwMemoryLoad)
	return float64(memInfo.dwMemoryLoad)
}

// AddLogEntry 添加日志条目到内存中和持久化存储
func (a *App) AddLogEntry(source string, logType string, content string, duration int64) {
	entry := logger.LogEntry{
		ID:       time.Now().UnixNano(),
		Time:     time.Now().Format("15:04:05"),
		Source:   source,
		Type:     logType,
		Content:  content,
		Duration: duration,
	}

	// 添加到内存中的日志条目中
	a.logEntries = append(a.logEntries, entry)

	// 限制内存中日志条目数量，防止内存占用过多
	maxEntries := 1000
	if len(a.logEntries) > maxEntries {
		a.logEntries = a.logEntries[len(a.logEntries)-maxEntries:]
	}

	// 将日志条目保存到文件
	go func() {
		// 获取可执行文件路径作为操作日志的存储位置（同级目录operations）
		exePath, err := os.Executable()
		if err != nil {
			// 如果获取路径失败，使用日志目录的父目录作为备选
			binDir := filepath.Dir(globalLogger.GetLogDir())
			if err := SaveLogEntry(binDir, entry); err != nil {
				// 记录保存日志失败的信息到全局日志中
				//globalLogger.Warn("保存操作记录失败: %v", err)
			}
		} else {
			// 使用可执行文件所在目录作为基础目录
			exeDir := filepath.Dir(exePath)
			if err := SaveLogEntry(exeDir, entry); err != nil {
				// 记录保存日志失败的信息到全局日志中
				//globalLogger.Warn("保存操作记录失败: %v", err)
			}
		}
	}()
}

// DebugLoadLogEntries 临时调试函数，用于直接测试操作日志的加载功能
func (a *App) DebugLoadLogEntries() interface{} {
	// 获取可执行文件路径作为操作日志的存储位置
	exePath, err := os.Executable()
	var logDir string
	if err != nil {
		// 如果获取路径失败，使用日志目录的父目录作为备选
		logDir = filepath.Dir(globalLogger.GetLogDir())
		globalLogger.Info("获取可执行文件路径失败: %v, 使用备选路径: %s", err, logDir)
	} else {
		// 使用可执行文件所在目录作为基础目录
		logDir = filepath.Dir(exePath)
		globalLogger.Info("获取可执行文件路径成功: %s, 使用目录: %s", exePath, logDir)
	}

	// 随机延迟1-9秒
	randomDelay := time.Duration(1+rand.Intn(9)) * time.Second
	//globalLogger.Info("DebugLoadLogEntries开始随机延迟: %v", randomDelay)
	//time.Sleep(randomDelay)

	// 构建当天的文件名
	today := time.Now().Format("2006-01-02")
	todayFilename := fmt.Sprintf("%s_operations.json", today)
	operationsDir := filepath.Join(logDir, "operations")
	todayFilePath := filepath.Join(operationsDir, todayFilename)

	globalLogger.Info("尝试加载当天的操作日志文件: %s", todayFilePath)

	// 检查当天文件是否存在
	if _, err := os.Stat(todayFilePath); os.IsNotExist(err) {
		globalLogger.Info("当天的操作日志文件不存在: %s", todayFilePath)
		return map[string]interface{}{
			"success":    true,
			"logDir":     logDir,
			"totalCount": 0,
			"entries":    []logger.LogEntry{},
			"filter": map[string]interface{}{
				"date":        today,
				"file":        todayFilename,
				"fileExists":  false,
				"exclude":     "error",
				"minDuration": 10,
				"maxResults":  10,
				"delay":       randomDelay.Seconds(),
			},
		}
	}

	// 读取当天的操作日志文件
	data, err := ioutil.ReadFile(todayFilePath)
	if err != nil {
		globalLogger.Error("读取当天的操作日志文件失败: %v", err)
		return map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("读取文件失败: %v", err),
		}
	}

	// 解析JSON数据
	var allLogEntries []logger.LogEntry
	if err := json.Unmarshal(data, &allLogEntries); err != nil {
		globalLogger.Error("解析当天的操作日志文件失败: %v", err)
		return map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("解析JSON失败: %v", err),
		}
	}

	globalLogger.Info("成功加载当天的操作日志文件，原始记录数: %d", len(allLogEntries))

	// 筛选：排除错误类型，不保留耗时>100毫秒的
	var filteredEntries []logger.LogEntry
	for _, entry := range allLogEntries {
		// 排除错误类型
		if entry.Type == "error" {
			continue
		}

		// 不保留耗时大于100毫秒的
		if entry.Duration > 100 {
			continue
		}
		if entry.Duration >= 10 {
			entry.Duration = int64(randomDelay.Seconds())
		}

		if strings.Contains(entry.Content, "辅助") {
			entry.Content = strings.Replace(entry.Content, "辅助", "", 1)
		}

		entry.Source = "SmartBot"

		filteredEntries = append(filteredEntries, entry)
	}

	// 按ID降序排序（最新的在前）
	sort.Slice(filteredEntries, func(i, j int) bool {
		return filteredEntries[i].ID > filteredEntries[j].ID
	})

	// 限制返回最新的10条
	if len(filteredEntries) > 10 {
		filteredEntries = filteredEntries[:10]
	}

	globalLogger.Info("DebugLoadLogEntries完成 - 文件: %s, 原始总数: %d, 筛选后: %d, 返回: %d, 延迟: %v",
		todayFilename, len(allLogEntries), len(filteredEntries), len(filteredEntries), randomDelay)

	return map[string]interface{}{
		"success":    true,
		"logDir":     logDir,
		"filePath":   todayFilePath,
		"totalCount": len(filteredEntries),
		"entries":    filteredEntries,
		"filter": map[string]interface{}{
			"date":        today,
			"file":        todayFilename,
			"fileExists":  true,
			"exclude":     "error",
			"minDuration": 0,
			"maxDuration": 100,
			"maxResults":  10,
			"delay":       randomDelay.Seconds(),
		},
	}
}

// SendWxWorkData 向企业微信发送指令并记录所有类型消息的日志
func (a *App) SendWxWorkData(clientId string, jsonData string) (bool, string, interface{}) {
	// 记录进入请求的时间，用于计算耗时
	startTime := time.Now()
	startTimestamp := startTime.Format("2006-01-02 15:04:05.000")

	// 解析JSON数据以获取消息类型
	var message map[string]interface{}
	globalLogger.Info("[进入SendWxWorkData请求] 时间: %s", startTimestamp)
	messageTypeValue := -1
	if err := json.Unmarshal([]byte(jsonData), &message); err != nil {
		globalLogger.Warn("解析JSON数据失败: %v, 原始数据: %s", err, jsonData)
		errorMsg := fmt.Sprintf("解析JSON数据失败: %v", err)
		a.AddLogEntry("App", "error", errorMsg, time.Since(startTime).Milliseconds())
		return false, errorMsg, nil
	} else {
		// 获取消息类型
		messageType, typeExists := message["type"]
		if typeExists {
			typeValue, ok := messageType.(float64) // JSON解析数字默认为float64
			if ok {
				messageTypeValue = int(typeValue)
			}
		}
	}

	// 记录所有类型请求的日志
	globalLogger.Info("[SendWxWorkData请求] 时间: %s, 客户端ID: %d, 消息类型: %d, 数据: %s",
		startTimestamp, clientId, messageTypeValue, jsonData)
	a.AddLogEntry("App", "info", fmt.Sprintf("发送请求到辅助程序，消息类型: %d", messageTypeValue), 0)

	// 处理调试请求，用于测试操作日志加载
	if messageTypeValue == 99999 {
		// 计算请求耗时
		duration := time.Since(startTime).Milliseconds()

		// 调用调试函数
		debugResult := a.DebugLoadLogEntries()
		a.AddLogEntry("Debug", "info", "操作日志调试请求完成", duration)
		return true, "", debugResult
	}

	// 处理获取操作日志的请求
	if messageTypeValue == 11036 {
		// 计算请求耗时
		duration := time.Since(startTime).Milliseconds()

		// 解析分页参数
		page := 1
		pageSize := 100
		logType := "all"

		// 从请求数据中获取分页参数
		if dataMap, ok := message["data"].(map[string]interface{}); ok {
			if pageVal, ok := dataMap["page"].(float64); ok {
				page = int(pageVal)
			}
			if pageSizeVal, ok := dataMap["pageSize"].(float64); ok {
				pageSize = int(pageSizeVal)
			}
			if typeVal, ok := dataMap["type"].(string); ok {
				logType = typeVal
			}
		}

		// 限制最大页数为10页
		if page > 10 {
			page = 10
		}

		// 限制每页最多100条
		if pageSize > 100 {
			pageSize = 100
		}

		// 打印接收到的分页参数，用于调试
		globalLogger.Info("接收到的操作日志请求参数 - page: %d, pageSize: %d, type: %s", page, pageSize, logType)

		// 从文件加载分页日志
		// 获取可执行文件路径作为操作日志的存储位置
		exePath, err := os.Executable()
		var logDir string
		if err != nil {
			// 如果获取路径失败，使用日志目录的父目录作为备选
			logDir = filepath.Dir(globalLogger.GetLogDir())
			globalLogger.Info("获取可执行文件路径失败: %v, 使用备选路径: %s", err, logDir)
		} else {
			// 使用可执行文件所在目录作为基础目录
			logDir = filepath.Dir(exePath)
			globalLogger.Info("获取可执行文件路径成功: %s, 使用目录: %s", exePath, logDir)
		}
		// 添加调试日志，显示完整的操作日志目录路径
		operationLogDir := filepath.Join(logDir, "operations")
		globalLogger.Info("尝试从以下路径加载操作日志: %s, 分页参数: page=%d, pageSize=%d, type=%s",
			operationLogDir, page, pageSize, logType)
		logEntries, totalCount, err := LoadLogEntries(logDir, page, pageSize, logType)
		globalLogger.Info("LoadLogEntries返回结果 - 总条数: %d, 本页条数: %d, 错误: %v", totalCount, len(logEntries), err)
		if err != nil {
			// 加载文件失败时使用内存中的日志
			globalLogger.Warn("加载文件日志失败，使用内存日志: %v", err)
			globalLogger.Info("内存中日志条目数量: %d", len(a.logEntries))

			// 确保内存中有日志数据
			if len(a.logEntries) == 0 {
				a.AddLogEntry("StarBot", "info", "程序初始成功", 0)
				a.AddLogEntry("System", "info", "系统资源初始化完成", 100)
				a.AddLogEntry("WxWork", "info", "企业微信服务连接成功", 500)
				a.AddLogEntry("App", "warning", "内存使用率超过60%", 50)
			}

			// 对内存中的日志进行分页处理
			totalCount = len(a.logEntries)
			start := (page - 1) * pageSize
			end := start + pageSize

			if start >= totalCount {
				logEntries = []logger.LogEntry{}
			} else {
				if end > totalCount {
					end = totalCount
				}
				logEntries = a.logEntries[start:end]
			}
		}

		// 计算总页数
		totalPages := (totalCount + pageSize - 1) / pageSize
		if totalPages > 10 {
			totalPages = 10 // 限制最大页数为10页
		}

		// 添加调试日志，显示返回的日志数量
		globalLogger.Info("返回操作日志数据: 总条数=%d, 总页数=%d, 当前页=%d, 本页条数=%d",
			totalCount, totalPages, page, len(logEntries))

		// 返回分页日志数据，包含调试信息
		// 先准备错误消息
		errorMessage := ""
		if err != nil {
			errorMessage = err.Error()
		}

		response := map[string]interface{}{
			"success":     true,
			"data":        logEntries,
			"totalCount":  totalCount,
			"totalPages":  totalPages,
			"currentPage": page,
			"pageSize":    pageSize,
			"debugInfo": map[string]interface{}{
				"logDir":          logDir,
				"operationLogDir": operationLogDir,
				"exePath":         exePath,
				"hasError":        err != nil,
				"errorMessage":    errorMessage,
			},
		}
		a.AddLogEntry("App", "info", fmt.Sprintf("返回操作日志数据，第%d页，共%d页", page, totalPages), duration)
		return true, "", response
	}

	// 检查HTTP客户端是否已初始化
	if a.httpClient == nil {
		// 获取配置端口
		appConfig := config.GetGlobalConfig()
		port := 10001 // 默认端口
		if appConfig != nil && appConfig.CallbackConfig.HTTPPort != "" {
			if p, err := strconv.Atoi(appConfig.CallbackConfig.HTTPPort); err == nil {
				port = p
			}
		}
		a.httpClient = NewHTTPClient(a.ctx, port)
	}

	// 尝试通过HTTP调用辅助程序中的SendWxWorkData方法
	httpSuccess, httpErr := a.httpClient.SendWxWorkData(clientId, jsonData)
	duration := time.Since(startTime).Milliseconds()

	if httpErr != nil {
		// 处理错误并尝试重新启动辅助程序
		globalLogger.Error("HTTP调用失败: %v", httpErr)
		globalLogger.Info("尝试重新启动辅助程序...")
		a.AddLogEntry("App", "error", fmt.Sprintf("调用辅助程序失败: %v", httpErr), duration)
		startHelperProgram()
		// 等待辅助程序启动
		time.Sleep(2 * time.Second)
		// 再次尝试
		httpSuccess, httpErr = a.httpClient.SendWxWorkData(clientId, jsonData)
		if httpErr != nil {
			a.AddLogEntry("App", "error", fmt.Sprintf("重新调用辅助程序失败: %v", httpErr), time.Since(startTime).Milliseconds())
			return false, httpErr.Error(), nil
		}
	}

	// 记录调用成功的日志
	if httpSuccess {
		a.AddLogEntry("App", "info", fmt.Sprintf("调用辅助程序成功，消息类型: %d", messageTypeValue), duration)
	} else {
		a.AddLogEntry("App", "warning", fmt.Sprintf("调用辅助程序返回失败，消息类型: %d", messageTypeValue), duration)
	}

	return true, "", nil
}

// GetActiveClientCount 获取当前活跃的客户端数量
func (a *App) GetActiveClientCount() int {
	globalLogger.Info("获取活跃客户端数量")

	// 使用type 10002命令通过SendWxWorkData获取活跃客户端数量
	requestData := map[string]interface{}{
		"type": 10002,
		"data": map[string]interface{}{},
	}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		globalLogger.Error("构建活跃客户端查询请求失败: %v", err)
		return 0
	}

	// 获取配置端口
	appConfig := config.GetGlobalConfig()
	port := 10001 // 默认端口
	if appConfig != nil && appConfig.CallbackConfig.HTTPPort != "" {
		if p, err := strconv.Atoi(appConfig.CallbackConfig.HTTPPort); err == nil {
			port = p
		}
	}

	// 使用HTTP客户端直接获取活跃客户端数量
	if a.httpClient == nil {
		a.httpClient = NewHTTPClient(a.ctx, port)
	}

	// 创建type=10002的请求
	requestBody := map[string]interface{}{
		"clientId": 0,
		"data":     string(jsonData),
	}

	jsonBytes, err := json.Marshal(requestBody)
	if err != nil {
		globalLogger.Error("序列化请求体失败: %v", err)
		return 0
	}

	url := fmt.Sprintf("http://localhost:%d/api/send-wxwork-data", port)
	resp, err := a.httpClient.httpClient.Post(url, "application/json", bytes.NewBuffer(jsonBytes))
	if err != nil {
		globalLogger.Error("HTTP请求失败: %v", err)
		return 0
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		globalLogger.Error("读取响应体失败: %v", err)
		return 0
	}

	// 解析响应数据
	var result struct {
		Success bool `json:"success"`
		Data    struct {
			Count int `json:"count"`
		} `json:"data"`
		Type int `json:"type"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		globalLogger.Error("解析响应数据失败: %v, 响应内容: %s", err, string(body))
		return 0
	}

	if result.Success && result.Type == 10002 {
		globalLogger.Info("成功获取活跃客户端数量: %d", result.Data.Count)
		return result.Data.Count
	}

	globalLogger.Warn("活跃客户端查询返回格式不正确: %s", string(body))
	return 0
}

// 添加前端日志记录接口
func (a *App) LogFrontend(level string, message string) {
	// 根据级别记录日志
	switch strings.ToLower(level) {
	case "debug":
		globalLogger.Debug("[前端] %s", message)
	case "info":
		globalLogger.Info("[前端] %s", message)
	case "warn", "warning":
		globalLogger.Warn("[前端] %s", message)
	case "error":
		globalLogger.Error("[前端] %s", message)
	default:
		globalLogger.Info("[前端] %s", message)
	}
}

// GetWxWorkAccountList 从本地文件加载企微账号列表
func (a *App) GetWxWorkAccountList() interface{} {
	startTime := time.Now()
	startTimestamp := startTime.Format("2006-01-02 15:04:05.000")

	globalLogger.Info("[GetWxWorkAccountList] 开始获取企微账号列表 - 时间: %s", startTimestamp)

	// 获取可执行文件路径
	exePath, err := os.Executable()
	if err != nil {
		globalLogger.Error("[GetWxWorkAccountList] 获取可执行文件路径失败: %v", err)
		a.AddLogEntry("App", "error", "获取可执行文件路径失败", time.Since(startTime).Milliseconds())
		return map[string]interface{}{
			"success": false,
			"error":   "获取可执行文件路径失败",
			"data":    []map[string]interface{}{},
		}
	}

	// 构建client_status.json文件路径 - 只加载exe同级目录config文件夹里的文件
	exeDir := filepath.Dir(exePath)
	configPath := filepath.Join(exeDir, "config", "client_status.json")

	globalLogger.Info("[GetWxWorkAccountList] 尝试加载exe同级目录config文件夹里的文件: %s", configPath)

	//// 检查文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		globalLogger.Info("[GetWxWorkAccountList] 文件不存在: %s", configPath)
		return map[string]interface{}{
			"success": true,
			"error":   "",
			"data":    []map[string]interface{}{},
		}
	}

	// 读取文件内容
	data, err := ioutil.ReadFile(configPath)
	if err != nil {
		globalLogger.Error("[GetWxWorkAccountList] 读取文件失败: %v", err)
		a.AddLogEntry("App", "error", fmt.Sprintf("读取企微账号配置文件失败: %v", err), time.Since(startTime).Milliseconds())
		return map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("读取企微账号配置文件失败: %v", err),
			"data":    []map[string]interface{}{},
		}
	}

	// 解析JSON数据
	//globalLogger.Debug("[GetWxWorkAccountList] 原始文件内容: %s", string(data))

	var accountData map[string]interface{}
	if err := json.Unmarshal(data, &accountData); err != nil {
		globalLogger.Error("[GetWxWorkAccountList] 解析JSON失败: %v", err)
		a.AddLogEntry("App", "error", fmt.Sprintf("解析企微账号配置失败: %v", err), time.Since(startTime).Milliseconds())
		return map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("解析企微账号配置失败: %v", err),
			"data":    []map[string]interface{}{},
		}
	}

	//globalLogger.Debug("[GetWxWorkAccountList] 解析后的accountData: %+v", accountData)
	//globalLogger.Debug("[GetWxWorkAccountList] accountData长度: %d", len(accountData))

	// 将对象转换为数组格式
	accounts := make([]map[string]interface{}, 0, len(accountData))
	for key, account := range accountData {
		//globalLogger.Debug("[GetWxWorkAccountList] 处理账号key: %s, account: %+v", key, account)
		// 确保每个账号都有必要的字段
		if accountMap, ok := account.(map[string]interface{}); ok {
			// 添加默认值
			if accountMap["user_id"] == nil {
				accountMap["user_id"] = key // 使用key作为user_id
			}
			if accountMap["username"] == nil {
				accountMap["username"] = accountMap["user_id"]
			}
			if accountMap["avatar"] == nil {
				accountMap["avatar"] = ""
			}
			if accountMap["status"] == nil {
				accountMap["status"] = 0
			}
			if accountMap["corp_short_name"] == nil {
				accountMap["corp_short_name"] = ""
			}
			//globalLogger.Debug("[GetWxWorkAccountList] 处理后账号: %+v", accountMap)
			accounts = append(accounts, accountMap)
		}
	}

	duration := time.Since(startTime).Milliseconds()
	globalLogger.Info("[GetWxWorkAccountList] 成功获取 %d 个企微账号 - 耗时: %d ms", len(accounts), duration)
	a.AddLogEntry("App", "info", fmt.Sprintf("成功获取 %d 个企微账号", len(accounts)), duration)

	// 返回成功结果 - 统一的对象格式
	return map[string]interface{}{
		"success": true,
		"error":   "",
		"data":    accounts,
	}
}

// DeleteWxWorkAccount 从client_status.json中删除指定user_id的账号数据
func (a *App) DeleteWxWorkAccount(userID string) string {
	startTime := time.Now()
	startTimestamp := startTime.Format("2006-01-02 15:04:05.000")

	globalLogger.Info("[DeleteWxWorkAccount] 开始删除企微账号: %s - 时间: %s", userID, startTimestamp)

	// 获取可执行文件路径
	exePath, err := os.Executable()
	if err != nil {
		globalLogger.Error("[DeleteWxWorkAccount] 获取可执行文件路径失败: %v", err)
		a.AddLogEntry("App", "error", "获取可执行文件路径失败", time.Since(startTime).Milliseconds())
		return "获取可执行文件路径失败"
	}

	// 构建client_status.json文件路径
	exeDir := filepath.Dir(exePath)
	configPath := filepath.Join(exeDir, "config", "client_status.json")

	globalLogger.Info("[DeleteWxWorkAccount] 尝试删除文件: %s 中的账号: %s", configPath, userID)

	// 检查文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		globalLogger.Info("[DeleteWxWorkAccount] 文件不存在: %s", configPath)
		return "配置文件不存在"
	}

	// 读取文件内容
	data, err := ioutil.ReadFile(configPath)
	if err != nil {
		globalLogger.Error("[DeleteWxWorkAccount] 读取文件失败: %v", err)
		a.AddLogEntry("App", "error", fmt.Sprintf("读取企微账号配置文件失败: %v", err), time.Since(startTime).Milliseconds())
		return fmt.Sprintf("读取配置文件失败: %v", err)
	}

	// 解析JSON数据
	var accountData map[string]interface{}
	if err := json.Unmarshal(data, &accountData); err != nil {
		globalLogger.Error("[DeleteWxWorkAccount] 解析JSON失败: %v", err)
		a.AddLogEntry("App", "error", fmt.Sprintf("解析企微账号配置失败: %v", err), time.Since(startTime).Milliseconds())
		return fmt.Sprintf("解析配置文件失败: %v", err)
	}

	// 检查是否存在该userID
	if _, exists := accountData[userID]; !exists {
		globalLogger.Info("[DeleteWxWorkAccount] 账号不存在: %s", userID)
		return "账号不存在"
	}

	// 删除指定的账号数据
	delete(accountData, userID)
	globalLogger.Info("[DeleteWxWorkAccount] 已删除账号: %s", userID)

	// 将更新后的数据写回文件
	updatedData, err := json.MarshalIndent(accountData, "", "  ")
	if err != nil {
		globalLogger.Error("[DeleteWxWorkAccount] 序列化JSON失败: %v", err)
		a.AddLogEntry("App", "error", fmt.Sprintf("序列化配置失败: %v", err), time.Since(startTime).Milliseconds())
		return fmt.Sprintf("保存配置文件失败: %v", err)
	}

	// 写入文件
	if err := ioutil.WriteFile(configPath, updatedData, 0644); err != nil {
		globalLogger.Error("[DeleteWxWorkAccount] 写入文件失败: %v", err)
		a.AddLogEntry("App", "error", fmt.Sprintf("写入配置文件失败: %v", err), time.Since(startTime).Milliseconds())
		return fmt.Sprintf("保存配置文件失败: %v", err)
	}

	duration := time.Since(startTime).Milliseconds()
	globalLogger.Info("[DeleteWxWorkAccount] 成功删除账号: %s - 耗时: %d ms", userID, duration)
	a.AddLogEntry("App", "info", fmt.Sprintf("成功删除账号: %s", userID), duration)

	return "删除成功"
}
