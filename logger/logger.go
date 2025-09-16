package logger

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"

	"erc20-listener/env"
)

var Log *logrus.Logger

type LogConfig struct {
	Filename      string
	Level         string
	MaxSize       int
	MaxBackups    int
	MaxAge        int
	Compress      bool
	ErrorFilename string
	LogDir        string
}

func loadEnvLogConfig() LogConfig {
	// Fallback: if LOG_DIR not present (even after main attempted load) try Overload and manual parse
	if _, ok := os.LookupEnv("LOG_DIR"); !ok {
		_ = godotenv.Overload(".env.local", ".env") // idempotent; silently ignore
		if _, ok2 := os.LookupEnv("LOG_DIR"); !ok2 {
			manualLoadKeyFromDotEnv("LOG_DIR")
		}
	}
	return LogConfig{
		Filename:      cleanEnvVal(os.Getenv("LOG_FILENAME")),
		Level:         cleanEnvVal(os.Getenv("LOG_LEVEL")),
		MaxSize:       env.GetEnvAsInt("LOG_MAX_SIZE", 10),
		MaxBackups:    env.GetEnvAsInt("LOG_MAX_BACKUPS", 3),
		MaxAge:        env.GetEnvAsInt("LOG_MAX_AGE", 7),
		Compress:      env.GetEnvAsBool("LOG_COMPRESS", false),
		ErrorFilename: cleanEnvVal(os.Getenv("ERROR_LOG_FILENAME")),
		LogDir:        cleanEnvVal(os.Getenv("LOG_DIR")),
	}
}

// cleanEnvVal trims spaces, BOM, CR and surrounding quotes
func cleanEnvVal(v string) string {
	if v == "" {
		return v
	}
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "\ufeff")
	v = strings.TrimSuffix(v, "\r")
	if len(v) >= 2 {
		if (v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'') {
			v = v[1 : len(v)-1]
		}
	}
	return v
}

// manualLoadKeyFromDotEnv parses .env (and .env.local first if exists) manually for a single key to handle edge cases (BOM, hidden chars) not picked up due to earlier empty export
func manualLoadKeyFromDotEnv(key string) {
	// search order: .env.local then .env
	candidates := []string{".env.local", ".env"}
	for _, f := range candidates {
		fi, err := os.Stat(f)
		if err != nil || fi.IsDir() {
			continue
		}
		file, err := os.Open(f)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			// remove BOM if at very beginning
			line = strings.TrimPrefix(line, "\ufeff")
			if strings.HasPrefix(line, key+"=") {
				val := strings.TrimPrefix(line, key+"=")
				os.Setenv(key, cleanEnvVal(val))
				file.Close()
				return
			}
		}
		file.Close()
	}
}

func ensureDir(filePath string) {
	if filePath == "" || filePath == "-" {
		return
	}
	dir := filepath.Dir(filePath)
	if dir == "." || dir == "/" {
		return
	}
	_ = os.MkdirAll(dir, 0755)
}

// 路径解析：支持 ~ 和 $VAR 展开；如果 filename 不含 / 则与 dir 组合
func resolvePath(dir, filename, defaultName string) string {
	if filename == "" {
		filename = defaultName
	}
	if filename == "-" {
		return "-"
	}
	expanded := os.ExpandEnv(filename)
	if strings.HasPrefix(expanded, "~") {
		if home, err := os.UserHomeDir(); err == nil {
			expanded = filepath.Join(home, strings.TrimPrefix(expanded, "~"))
		}
	}
	// 已经是绝对或包含路径
	if strings.Contains(expanded, "/") {
		return filepath.Clean(expanded)
	}
	if dir != "" {
		expanded = os.ExpandEnv(dir)
		if strings.HasPrefix(expanded, "~") {
			if home, err := os.UserHomeDir(); err == nil {
				expanded = filepath.Join(home, strings.TrimPrefix(expanded, "~"))
			}
		}
		return filepath.Clean(filepath.Join(expanded, filename))
	}
	return expanded
}

func InitLogger() {
	cfg := loadEnvLogConfig()
	// 解析主/错误日志路径 (use cfg.LogDir)
	cfg.Filename = resolvePath(cfg.LogDir, cfg.Filename, "app.log")
	cfg.ErrorFilename = resolvePath(cfg.LogDir, cfg.ErrorFilename, "error.log")

	l := logrus.New()
	level, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	l.SetLevel(level)

	var writers []io.Writer
	// 永远输出到控制台，避免空 writer
	writers = append(writers, os.Stdout)
	// 输出到文件
	if cfg.Filename != "" && cfg.Filename != "-" {
		ensureDir(cfg.Filename)
		rotator := &lumberjack.Logger{
			Filename:   cfg.Filename,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   cfg.Compress,
		}
		writers = append(writers, rotator)
	}
	l.SetOutput(io.MultiWriter(writers...))
	// JSON 格式(如需要可放开)
	// l.SetFormatter(&logrus.JSONFormatter{})

	// Error 分流
	if cfg.ErrorFilename != "" && cfg.ErrorFilename != "-" {
		ensureDir(cfg.ErrorFilename)
		errRotator := &lumberjack.Logger{
			Filename:   cfg.ErrorFilename,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   cfg.Compress,
		}
		l.AddHook(&errorSplitHook{
			writer:    errRotator,
			formatter: l.Formatter,
		})
	}
	Log = l
	Log.Info("logger initialized")
	wd, _ := os.Getwd()
	_, rawExists := os.LookupEnv("LOG_DIR")
	Log.WithFields(logrus.Fields{
		"file":       cfg.Filename,
		"errorFile":  cfg.ErrorFilename,
		"logDir":     cfg.LogDir,
		"logDirSet":  rawExists,
		"level":      level.String(),
		"maxSizeMB":  cfg.MaxSize,
		"maxBackups": cfg.MaxBackups,
		"maxAgeDays": cfg.MaxAge,
		"compress":   cfg.Compress,
		"cwd":        wd,
	}).Info("logger initialized")
}
