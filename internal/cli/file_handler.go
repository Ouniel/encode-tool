package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// FileHandler 文件处理器
type FileHandler struct {
	maxFileSize int64 // 最大文件大小限制
}

// NewFileHandler 创建新的文件处理器
func NewFileHandler() *FileHandler {
	return &FileHandler{
		maxFileSize: 100 * 1024 * 1024, // 100MB
	}
}

// ReadFile 读取文件内容
func (fh *FileHandler) ReadFile(filePath string) ([]byte, error) {
	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("文件不存在: %s", filePath)
	}

	// 检查文件大小
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("无法获取文件信息: %v", err)
	}

	if fileInfo.Size() > fh.maxFileSize {
		return nil, fmt.Errorf("文件太大: %d bytes (最大: %d bytes)", fileInfo.Size(), fh.maxFileSize)
	}

	// 读取文件内容
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %v", err)
	}

	return data, nil
}

// WriteFile 写入文件内容
func (fh *FileHandler) WriteFile(filePath string, data []byte) error {
	// 创建目录（如果不存在）
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %v", err)
	}

	// 写入文件
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %v", err)
	}

	return nil
}

// AppendFile 追加内容到文件
func (fh *FileHandler) AppendFile(filePath string, data []byte) error {
	// 创建目录（如果不存在）
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %v", err)
	}

	// 打开文件（追加模式）
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("打开文件失败: %v", err)
	}
	defer file.Close()

	// 写入数据
	if _, err := file.Write(data); err != nil {
		return fmt.Errorf("写入文件失败: %v", err)
	}

	return nil
}

// ReadLines 逐行读取文件
func (fh *FileHandler) ReadLines(filePath string) ([]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %v", err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("读取文件失败: %v", err)
	}

	return lines, nil
}

// WriteLines 逐行写入文件
func (fh *FileHandler) WriteLines(filePath string, lines []string) error {
	// 创建目录（如果不存在）
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %v", err)
	}

	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %v", err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	for _, line := range lines {
		if _, err := writer.WriteString(line + "\n"); err != nil {
			return fmt.Errorf("写入文件失败: %v", err)
		}
	}

	return nil
}

// BatchReadFiles 批量读取文件
func (fh *FileHandler) BatchReadFiles(filePaths []string) (map[string][]byte, error) {
	results := make(map[string][]byte)
	
	for _, filePath := range filePaths {
		data, err := fh.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("读取文件 %s 失败: %v", filePath, err)
		}
		results[filePath] = data
	}

	return results, nil
}

// GetFileInfo 获取文件信息
func (fh *FileHandler) GetFileInfo(filePath string) (*FileInfo, error) {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("获取文件信息失败: %v", err)
	}

	return &FileInfo{
		Name:    fileInfo.Name(),
		Path:    filePath,
		Size:    fileInfo.Size(),
		ModTime: fileInfo.ModTime(),
		IsDir:   fileInfo.IsDir(),
	}, nil
}

// FindFiles 查找文件
func (fh *FileHandler) FindFiles(dir string, pattern string) ([]string, error) {
	var files []string
	
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		if !info.IsDir() {
			matched, err := filepath.Match(pattern, info.Name())
			if err != nil {
				return err
			}
			if matched {
				files = append(files, path)
			}
		}
		
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("查找文件失败: %v", err)
	}

	return files, nil
}

// DetectFileType 检测文件类型
func (fh *FileHandler) DetectFileType(filePath string) (string, error) {
	data, err := fh.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	// 检测文件类型
	if len(data) == 0 {
		return "empty", nil
	}

	// 检查是否为文本文件
	if fh.isTextFile(data) {
		return "text", nil
	}

	// 检查常见的二进制文件类型
	if len(data) >= 4 {
		header := data[:4]
		switch {
		case string(header[:2]) == "PK":
			return "zip", nil
		case string(header[:4]) == "\x89PNG":
			return "png", nil
		case string(header[:3]) == "GIF":
			return "gif", nil
		case string(header[:2]) == "\xFF\xD8":
			return "jpeg", nil
		case string(header[:4]) == "%PDF":
			return "pdf", nil
		}
	}

	return "binary", nil
}

// isTextFile 检查是否为文本文件
func (fh *FileHandler) isTextFile(data []byte) bool {
	if len(data) == 0 {
		return true
	}

	// 检查前1024字节
	checkSize := len(data)
	if checkSize > 1024 {
		checkSize = 1024
	}

	for i := 0; i < checkSize; i++ {
		b := data[i]
		// 检查是否包含不可打印字符（除了常见的控制字符）
		if b < 32 && b != '\t' && b != '\n' && b != '\r' {
			return false
		}
		// 检查是否包含高位字符
		if b > 126 {
			// 可能是UTF-8编码，进行简单检查
			if !fh.isValidUTF8Byte(data, i) {
				return false
			}
		}
	}

	return true
}

// isValidUTF8Byte 简单的UTF-8字节检查
func (fh *FileHandler) isValidUTF8Byte(data []byte, index int) bool {
	if index >= len(data) {
		return false
	}

	b := data[index]
	if b < 128 {
		return true // ASCII字符
	}

	// 简单的UTF-8多字节字符检查
	if b >= 194 && b <= 244 {
		return true
	}

	return false
}

// CreateBackup 创建文件备份
func (fh *FileHandler) CreateBackup(filePath string) (string, error) {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return "", fmt.Errorf("源文件不存在: %s", filePath)
	}

	// 生成备份文件名
	ext := filepath.Ext(filePath)
	base := strings.TrimSuffix(filePath, ext)
	backupPath := fmt.Sprintf("%s.backup%s", base, ext)

	// 如果备份文件已存在，添加数字后缀
	counter := 1
	for {
		if _, err := os.Stat(backupPath); os.IsNotExist(err) {
			break
		}
		backupPath = fmt.Sprintf("%s.backup%d%s", base, counter, ext)
		counter++
	}

	// 复制文件
	data, err := fh.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("读取源文件失败: %v", err)
	}

	if err := fh.WriteFile(backupPath, data); err != nil {
		return "", fmt.Errorf("创建备份文件失败: %v", err)
	}

	return backupPath, nil
}

// FileInfo 文件信息结构
type FileInfo struct {
	Name    string
	Path    string
	Size    int64
	ModTime interface{}
	IsDir   bool
}

// StreamProcessor 流处理器，用于处理大文件
type StreamProcessor struct {
	bufferSize int
}

// NewStreamProcessor 创建新的流处理器
func NewStreamProcessor(bufferSize int) *StreamProcessor {
	if bufferSize <= 0 {
		bufferSize = 64 * 1024 // 默认64KB
	}
	return &StreamProcessor{
		bufferSize: bufferSize,
	}
}

// ProcessStream 流式处理文件
func (sp *StreamProcessor) ProcessStream(inputPath, outputPath string, processor func([]byte) ([]byte, error)) error {
	inputFile, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("打开输入文件失败: %v", err)
	}
	defer inputFile.Close()

	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建输出文件失败: %v", err)
	}
	defer outputFile.Close()

	buffer := make([]byte, sp.bufferSize)
	reader := bufio.NewReader(inputFile)
	writer := bufio.NewWriter(outputFile)
	defer writer.Flush()

	for {
		n, err := reader.Read(buffer)
		if err != nil && err != io.EOF {
			return fmt.Errorf("读取文件失败: %v", err)
		}

		if n == 0 {
			break
		}

		// 处理数据块
		processed, err := processor(buffer[:n])
		if err != nil {
			return fmt.Errorf("处理数据失败: %v", err)
		}

		// 写入处理后的数据
		if _, err := writer.Write(processed); err != nil {
			return fmt.Errorf("写入文件失败: %v", err)
		}

		if err == io.EOF {
			break
		}
	}

	return nil
}