package middleware

import (
	"bufio"
	"bytes"
	"io"
	"math/rand"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type AccessLoggerConfig struct {
	Logger               *logrus.Logger
	SkipPaths            map[string]struct{}
	SlowThreshold        time.Duration
	SampleRate           float64
	Headers              []string
	CaptureBodyBytes     int
	CaptureResponseBytes int
	RequestIDHeader      string
}

func NewAccessLogger(cfg AccessLoggerConfig) gin.HandlerFunc {
	if cfg.Logger == nil {
		panic("AccessLoggerConfig.Logger is nil")
	}
	if cfg.SampleRate <= 0 {
		cfg.SampleRate = 1
	}
	if cfg.RequestIDHeader == "" {
		cfg.RequestIDHeader = "X-Request-Id"
	}
	headerSet := make([]string, 0, len(cfg.Headers))
	for _, h := range cfg.Headers {
		if h = strings.TrimSpace(h); h != "" {
			headerSet = append(headerSet, h)
		}
	}
	return func(c *gin.Context) {
		// 采样
		if cfg.SampleRate < 1 {
			if rand.Float64() > cfg.SampleRate {
				c.Next()
				return
			}
		}

		start := time.Now()

		// 请求ID
		reqID := c.GetHeader(cfg.RequestIDHeader)
		if reqID == "" {
			reqID = uuid.NewString()
		}
		c.Writer.Header().Set(cfg.RequestIDHeader, reqID)
		c.Set("request_id", reqID)

		path := c.Request.URL.Path
		if _, skip := cfg.SkipPaths[path]; skip {
			c.Next()
			return
		}

		// 可选抓取请求体（仅一次性读取，限制大小）
		var reqBodySnippet string
		if cfg.CaptureBodyBytes > 0 && c.Request.Body != nil && c.Request.ContentLength != 0 {
			limited := io.LimitReader(c.Request.Body, int64(cfg.CaptureBodyBytes))
			buf, _ := io.ReadAll(limited)
			reqBodySnippet = string(buf)
			// 恢复 body 给后续 handler
			rest, _ := io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(io.MultiReader(bytes.NewReader(buf), bytes.NewReader(rest)))
		}

		// 包装响应以截取响应体片段
		var respBuf *bytes.Buffer
		origWriter := c.Writer
		if cfg.CaptureResponseBytes > 0 {
			respBuf = bytes.NewBuffer(make([]byte, 0, cfg.CaptureResponseBytes))
			c.Writer = &bodyCaptureWriter{
				ResponseWriter: origWriter,
				buf:            respBuf,
				limit:          cfg.CaptureResponseBytes,
			}
		}

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		size := c.Writer.Size()

		level := logrus.InfoLevel
		if status >= 500 {
			level = logrus.ErrorLevel
		} else if status >= 400 {
			level = logrus.WarnLevel
		}
		if cfg.SlowThreshold > 0 && latency > cfg.SlowThreshold && level < logrus.WarnLevel {
			level = logrus.WarnLevel
		}

		entry := cfg.Logger.WithFields(logrus.Fields{
			"request_id": reqID,
			"method":     c.Request.Method,
			"path":       path,
			"raw_query":  c.Request.URL.RawQuery,
			"status":     status,
			"latency_ms": float64(latency.Microseconds()) / 1000.0,
			"ip":         clientIP(c),
			"host":       c.Request.Host,
			"referer":    c.Request.Referer(),
			"ua":         c.Request.UserAgent(),
			"resp_bytes": size,
		})

		// 路由 pattern (需 Gin 1.8+)
		if route := c.FullPath(); route != "" {
			entry = entry.WithField("route", route)
		}

		// 头字段
		for _, h := range headerSet {
			if v := c.GetHeader(h); v != "" {
				entry = entry.WithField("h_"+canonicalKey(h), v)
			}
		}

		// 用户ID（如果上游鉴权中间件写入）
		if uid, ok := c.Get("user_id"); ok {
			entry = entry.WithField("user_id", uid)
		}

		// 错误
		if len(c.Errors) > 0 {
			entry = entry.WithField("errors", c.Errors.String())
		}

		// 请求体片段
		if reqBodySnippet != "" {
			entry = entry.WithField("req_body_snippet", reqBodySnippet)
		}

		// 响应体片段
		if respBuf != nil && respBuf.Len() > 0 {
			entry = entry.WithField("resp_body_snippet", respBuf.String())
		}

		msg := "access"
		switch {
		case status >= 500:
			entry.Log(level, msg)
		case status >= 400:
			entry.Log(level, msg)
		default:
			entry.Log(level, msg)
		}
	}
}

// 包装 ResponseWriter 以截取响应体片段
type bodyCaptureWriter struct {
	gin.ResponseWriter
	buf   *bytes.Buffer
	limit int
}

func (w *bodyCaptureWriter) Write(b []byte) (int, error) {
	if w.limit > 0 && w.buf.Len() < w.limit {
		remain := w.limit - w.buf.Len()
		if len(b) > remain {
			w.buf.Write(b[:remain])
		} else {
			w.buf.Write(b)
		}
	}
	return w.ResponseWriter.Write(b)
}

// 处理 hijack 情况避免 panic
func (w *bodyCaptureWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hj, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, http.ErrHijacked
	}
	return hj.Hijack()
}

func clientIP(c *gin.Context) string {
	// 优先 X-Forwarded-For
	if xff := c.GetHeader("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	if rip := c.GetHeader("X-Real-IP"); rip != "" {
		return rip
	}
	return c.ClientIP()
}

func canonicalKey(k string) string {
	return strings.ToLower(strings.ReplaceAll(k, "-", "_"))
}

// 工具：生成 SkipPaths Map
func BuildSkipPathSet(csv string) map[string]struct{} {
	m := make(map[string]struct{})
	for _, p := range strings.Split(csv, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			m[p] = struct{}{}
		}
	}
	return m
}

// 从环境变量构建配置（供 main 使用）
func BuildAccessLoggerConfig(l *logrus.Logger) AccessLoggerConfig {
	slowMs := envInt("ACCESSLOG_SLOW_THRESHOLD_MS", 0)
	return AccessLoggerConfig{
		Logger:               l,
		SkipPaths:            BuildSkipPathSet(os.Getenv("ACCESSLOG_SKIP_PATHS")),
		SlowThreshold:        time.Duration(slowMs) * time.Millisecond,
		SampleRate:           envFloat("ACCESSLOG_SAMPLE_RATE", 1.0),
		Headers:              splitCSV(os.Getenv("ACCESSLOG_HEADERS")),
		CaptureBodyBytes:     envInt("ACCESSLOG_CAPTURE_BODY_BYTES", 0),
		CaptureResponseBytes: envInt("ACCESSLOG_CAPTURE_RESPONSE_BYTES", 0),
		RequestIDHeader:      os.Getenv("REQUEST_ID_HEADER"),
	}
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func envInt(key string, def int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func envFloat(key string, def float64) float64 {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}
