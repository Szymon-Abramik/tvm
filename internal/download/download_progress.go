package download

import (
	"fmt"
	"io"
	"math"
	"strings"
	"time"
)

type downloadProgressReader struct {
	src        io.Reader
	progress   io.Writer
	name       string
	total      int64
	written    int64
	lastRender time.Time
	done       bool
}

func newDownloadProgressReader(src io.Reader, progress io.Writer, name string, total int64) *downloadProgressReader {
	reader := &downloadProgressReader{
		src:      src,
		progress: progress,
		name:     name,
		total:    total,
	}
	reader.render(false)
	return reader
}

func (r *downloadProgressReader) Read(p []byte) (int, error) {
	n, err := r.src.Read(p)
	if n > 0 {
		r.written += int64(n)
		r.render(err == io.EOF)
	}
	if err == io.EOF && n == 0 {
		r.render(true)
	}
	return n, err
}

func (r *downloadProgressReader) render(done bool) {
	if done && r.done {
		return
	}
	now := time.Now()
	if !done && !r.lastRender.IsZero() && now.Sub(r.lastRender) < 100*time.Millisecond {
		return
	}
	r.lastRender = now
	if done {
		r.done = true
	}

	columns := progressColumns(r.progress)
	line := r.line(done, columns)
	fmt.Fprint(r.progress, "\r\x1b[2K", fitProgressLine(line, columns))
	if done {
		fmt.Fprintln(r.progress)
	}
}

func (r *downloadProgressReader) line(done bool, columns int) string {
	name := shortProgressName(r.name, progressNameWidth(columns))
	status := "downloading"
	if done {
		status = "downloaded "
	}
	if r.total > 0 {
		ratio := math.Min(float64(r.written)/float64(r.total), 1)
		barWidth := progressBarWidth(columns)
		filled := int(ratio * float64(barWidth))
		if done {
			filled = barWidth
		}
		if columns < 24 {
			return fmt.Sprintf("%s %3.0f%%", strings.TrimSpace(status), ratio*100)
		}
		if columns < 48 {
			return fmt.Sprintf("%s %3.0f%% %s/%s", strings.TrimSpace(status), ratio*100, formatBytes(r.written), formatBytes(r.total))
		}
		bar := strings.Repeat("#", filled) + strings.Repeat("-", barWidth-filled)
		return fmt.Sprintf("%s %-*s %3.0f%% [%s] %s/%s", status, len(name), name, ratio*100, bar, formatBytes(r.written), formatBytes(r.total))
	}
	if columns < 24 {
		return fmt.Sprintf("%s %s", strings.TrimSpace(status), formatBytes(r.written))
	}
	return fmt.Sprintf("%s %-*s %s", status, len(name), name, formatBytes(r.written))
}

func clearProgressLine(progress io.Writer) {
	fmt.Fprint(progress, "\r\x1b[2K")
}

func progressColumns(progress io.Writer) int {
	if width, ok := terminalWidth(progress); ok {
		return width
	}
	return 80
}

func progressNameWidth(columns int) int {
	switch {
	case columns >= 100:
		return 28
	case columns >= 72:
		return 22
	case columns >= 48:
		return 14
	default:
		return 0
	}
}

func progressBarWidth(columns int) int {
	switch {
	case columns >= 100:
		return 24
	case columns >= 72:
		return 16
	case columns >= 48:
		return 8
	default:
		return 0
	}
}

func fitProgressLine(line string, columns int) string {
	if columns <= 0 {
		return line
	}
	if columns <= 1 {
		return ""
	}
	if len(line) < columns {
		return line
	}
	return line[:columns-1]
}

func shortProgressName(name string, max int) string {
	if max <= 0 {
		return ""
	}
	if len(name) <= max {
		return name
	}
	suffix := 8
	if max < suffix+4 {
		suffix = max / 2
	}
	prefix := max - suffix - 3
	if prefix < 1 {
		return name[:max]
	}
	return name[:prefix] + "..." + name[len(name)-suffix:]
}

func formatBytes(value int64) string {
	const unit = 1024
	if value < unit {
		return fmt.Sprintf("%d B", value)
	}
	div, exp := int64(unit), 0
	for n := value / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(value)/float64(div), "KMGTPE"[exp])
}
