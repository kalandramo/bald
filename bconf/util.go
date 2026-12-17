package bconf

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/types/known/durationpb"
)

// validateAddress 校验地址是否为合法的 :port 或 ip:port 格式。
func validateAddress(addr string) error {
	// 默认 server 地址常为 ":port"。先识别这条无主机名的常见形式，
	// 避免进入通用 SplitHostPort 与 LookupPort 路径。
	if len(addr) > 1 && addr[0] == ':' {
		port := addr[1:]
		if port == "0" {
			return nil
		}
		if numericPortInRange(port) {
			return nil
		}
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("%q is not in a valid format (:port or ip:port): %w", addr, err)
	}
	if host != "" {
		if ip := net.ParseIP(host); ip == nil {
			return fmt.Errorf("%q is not a valid IP address", host)
		}
	}
	// 端口 0 为合法的"动态端口"（:0 由系统分配随机端口），需放行。
	if port == "0" {
		return nil
	}
	if p, err := net.LookupPort("tcp", port); err != nil || p < 1 || p > 65535 {
		if err != nil {
			return fmt.Errorf("%q is not a valid port: %w", port, err)
		}
		return fmt.Errorf("%q is not a valid port number", port) //cov:excl LookupPort 成功即 p∈[0,65535]，端口 "0" 已由上方 port=="0" 放行，err==nil 且越界不可达
	}
	return nil
}

func numericPortInRange(port string) bool {
	if port == "" {
		return false
	}
	n := 0
	for i := 0; i < len(port); i++ {
		digit := port[i] - '0'
		if digit > 9 {
			return false
		}
		n = n*10 + int(digit)
		if n > 65535 {
			return false
		}
	}
	return n > 0
}

// durationToString 把 *durationpb.Duration 格式化为 viper/protojson 兼容的 "Ns" 形式。
func durationToString(d *durationpb.Duration) string {
	if d == nil {
		return "0s"
	}
	return d.AsDuration().String()
}

// parseDuration 解析 "10s" / "1m30s" 为 *durationpb.Duration。
func parseDuration(s string) (*durationpb.Duration, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return durationpb.New(0), nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return nil, fmt.Errorf("invalid duration %q: %w", s, err)
	}
	return durationpb.New(d), nil
}

// --- 标量解析（供 flag 值写入器使用） ---

func parseBool(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "t", "true", "yes", "y", "on":
		return true, nil
	case "0", "f", "false", "no", "n", "off", "":
		return false, nil
	}
	return strconv.ParseBool(s)
}

func parseInt32(s string) (int32, error) {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 32)
	return int32(n), err
}

func parseInt64(s string) (int64, error) {
	return strconv.ParseInt(strings.TrimSpace(s), 10, 64)
}

func parseUint32(s string) (uint32, error) {
	n, err := strconv.ParseUint(strings.TrimSpace(s), 10, 32)
	return uint32(n), err
}

func parseUint64(s string) (uint64, error) {
	return strconv.ParseUint(strings.TrimSpace(s), 10, 64)
}

func parseFloat32(s string) (float32, error) {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 32)
	return float32(f), err
}

func parseFloat64(s string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(s), 64)
}

// hostname 返回当前主机名；失败时返回 "unknown"。
// 供 NewBootstrap 填 App.Id 默认值。主机名进程生命周期内不变，故进程内记忆化：
// NewBootstrap 在配置装载热路径上每 op 构造一次默认契约，不缓存则每次都付
// os.Hostname 的 syscall 与中间分配（Sysctl/nametomib/ByteSliceFromString）。
var hostname = sync.OnceValue(func() string {
	h, err := os.Hostname()
	if err != nil {
		return "unknown" //cov:excl os.Hostname 在 darwin/linux 读 uname，进程内不失败，错误分支无法注入
	}
	return h
})
