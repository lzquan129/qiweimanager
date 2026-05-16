package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"qiweimanager/logger"
)

// SaveLogEntry 将单个日志条目保存到专门的操作日志文件
func SaveLogEntry(logDir string, entry logger.LogEntry) error {
	// 创建操作日志目录
	operationLogDir := filepath.Join(logDir, "operations") // 使用传入的logDir和operations子目录
	if err := os.MkdirAll(operationLogDir, 0755); err != nil {
		return fmt.Errorf("无法创建操作日志目录: %v", err)
	}

	// 使用日期创建日志文件
	today := time.Now().Format("2006-01-02")
	logFileName := fmt.Sprintf("%s_operations.json", today)
	logFilePath := filepath.Join(operationLogDir, logFileName)

	// 读取现有日志
	var logEntries []logger.LogEntry

	// 检查文件是否存在且不为空
	if info, err := os.Stat(logFilePath); err == nil && info.Size() > 0 {
		byteValue, err := ioutil.ReadFile(logFilePath)
		if err != nil {
			return fmt.Errorf("读取日志文件失败: %v", err)
		}

		if err := json.Unmarshal(byteValue, &logEntries); err != nil {
			return fmt.Errorf("解析日志文件失败: %v", err)
		}
	}

	// 添加新日志条目
	logEntries = append(logEntries, entry)

	// 限制日志条目数量，只保留最近的1000条
	if len(logEntries) > 1000 {
		logEntries = logEntries[len(logEntries)-1000:]
	}

	// 序列化日志 - 确保生成标准的JSON数组格式
	jsonData, err := json.MarshalIndent(logEntries, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化日志失败: %v", err)
	}

	// 使用ioutil.WriteFile覆盖整个文件，确保每次都是完整的JSON数组
	// 避免追加写入导致的格式问题
	if err := ioutil.WriteFile(logFilePath, jsonData, 0644); err != nil {
		return fmt.Errorf("写入日志文件失败: %v", err)
	}

	// 管理日志文件，只保留最近7天的
	go manageLogFiles(operationLogDir)

	return nil
}

// LoadLogEntries 从文件加载日志条目，支持分页和筛选
func LoadLogEntries(logDir string, page, pageSize int, logType string) ([]logger.LogEntry, int, error) {
	// 创建操作日志目录路径
	operationLogDir := filepath.Join(logDir, "operations") // 使用传入的logDir和operations子目录

	// 打印调试日志，显示完整路径
	fmt.Printf("[调试] 尝试加载操作日志，基础目录: %s\n", logDir)
	fmt.Printf("[调试] 完整操作日志目录: %s\n", operationLogDir)

	// 检查目录是否存在
	if _, err := os.Stat(operationLogDir); os.IsNotExist(err) {
		fmt.Printf("[调试] 操作日志目录不存在: %s\n", operationLogDir)
		return []logger.LogEntry{}, 0, nil
	}
	fmt.Printf("[调试] 操作日志目录存在: %s\n", operationLogDir)

	// 获取所有操作日志文件
	files, err := ioutil.ReadDir(operationLogDir)
	if err != nil {
		fmt.Printf("[调试] 读取日志目录失败: %v\n", err)
		return nil, 0, fmt.Errorf("读取日志目录失败: %v", err)
	}
	fmt.Printf("[调试] 找到 %d 个日志文件\n", len(files))

	// 按日期排序文件（最新的在前）
	sort.Slice(files, func(i, j int) bool {
		return files[i].ModTime().After(files[j].ModTime())
	})

	// 读取所有日志文件
	var allEntries []logger.LogEntry
	for _, file := range files {
		// 只处理JSON文件
		if !strings.HasSuffix(file.Name(), ".json") {
			fmt.Printf("[调试] 跳过非JSON文件: %s\n", file.Name())
			continue
		}

		filePath := filepath.Join(operationLogDir, file.Name())
		fmt.Printf("[调试] 尝试读取日志文件: %s\n", filePath)
		byteValue, err := ioutil.ReadFile(filePath)
		if err != nil {
			fmt.Printf("[调试] 读取文件失败: %v\n", err)
			continue
		}

		var entries []logger.LogEntry
		if err := json.Unmarshal(byteValue, &entries); err != nil {
			fmt.Printf("[调试] 解析文件失败: %v\n", err)
			continue
		}

		fmt.Printf("[调试] 成功读取文件: %s, 包含 %d 条日志\n", file.Name(), len(entries))
		// 添加到所有条目中
		allEntries = append(allEntries, entries...)
	}
	fmt.Printf("[调试] 总共读取到 %d 条日志\n", len(allEntries))

	// 按ID排序（最新的在前）
	sort.Slice(allEntries, func(i, j int) bool {
		return allEntries[i].ID > allEntries[j].ID
	})

	// 根据类型筛选
	if logType != "all" {
		fmt.Printf("[调试] 根据类型筛选日志: %s\n", logType)
		var filteredEntries []logger.LogEntry
		for _, entry := range allEntries {
			if entry.Type == logType {
				filteredEntries = append(filteredEntries, entry)
			}
		}
		allEntries = filteredEntries
		fmt.Printf("[调试] 筛选后剩余 %d 条日志\n", len(allEntries))
	}

	// 计算总页数
	totalCount := len(allEntries)

	// 处理分页
	start := (page - 1) * pageSize
	end := start + pageSize

	if start >= totalCount {
		return []logger.LogEntry{}, totalCount, nil
	}

	if end > totalCount {
		end = totalCount
	}

	return allEntries[start:end], totalCount, nil
}

// manageLogFiles 管理日志文件，只保留最近7天的
func manageLogFiles(operationLogDir string) {
	files, err := ioutil.ReadDir(operationLogDir)
	if err != nil {
		// 读取失败时静默跳过，不记录日志
		return
	}

	// 计算7天前的时间
	sevenDaysAgo := time.Now().AddDate(0, 0, -7)

	// 删除超过7天的日志文件
	for _, file := range files {
		if file.ModTime().Before(sevenDaysAgo) {
			filePath := filepath.Join(operationLogDir, file.Name())
			if err := os.Remove(filePath); err != nil {
				// 删除失败时静默跳过，不记录日志
			}
		}
	}
}
