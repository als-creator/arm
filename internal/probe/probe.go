// Package probe тестирует зеркала ALT Linux на доступность, свежесть и скорость.
package probe

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/als-creator/arm/internal/mirrors"
)

// Result — результат теста одного кандидата (зеркало+протокол).
type Result struct {
	Mirror            mirrors.Mirror `json:"mirror"`
	Scheme            string         `json:"scheme"`
	URL               string         `json:"url"` // scheme://host+distdir
	OK                bool           `json:"ok"`
	Complete          bool           `json:"complete"`
	Stale             bool           `json:"stale"`
	FreshnessUnknown  bool           `json:"freshness_unknown"`
	FreshnessMismatch bool           `json:"freshness_mismatch"`
	SpeedMBs          float64        `json:"speed_mbs"`
	ConnSec           float64        `json:"connect_sec"`
	Bytes             int64          `json:"bytes"`
	AgeHours          int            `json:"age_hours"`        // oldest section age (worst)
	AgeHoursNewest    int            `json:"age_hours_newest"` // newest section age (best), when known
	OldestModTime     time.Time      `json:"oldest_mod_time"`  // oldest Last-Modified across relpaths
	NewestModTime     time.Time      `json:"newest_mod_time"`  // newest Last-Modified across relpaths
	Reason            string         `json:"reason,omitempty"`
}

// Options управляет тестом.
type Options struct {
	MaxTime     time.Duration
	MaxAgeHours int
	AllowStale  bool
	Parallel    int
	Protocols   []string // "http","https" or both
}

// Progress сообщает о завершении одного кандидата.
type Progress struct {
	Done  int
	Total int
	Res   Result
}

// TestAll тестирует все зеркала параллельно и возвращает отсортированный рейтинг.
// progress может быть nil.
func TestAll(ctx context.Context, ms []mirrors.Mirror, relpaths []string, opt Options, progress func(Progress)) []Result {
	if opt.MaxTime <= 0 {
		opt.MaxTime = 15 * time.Second
	}
	if opt.MaxAgeHours <= 0 {
		opt.MaxAgeHours = 72
	}
	if opt.Parallel <= 0 {
		opt.Parallel = 6
	}
	if len(opt.Protocols) == 0 {
		opt.Protocols = []string{"https", "http"}
	}
	if len(relpaths) == 0 {
		return nil
	}

	type cand struct {
		m  mirrors.Mirror
		sc string
	}
	var cands []cand
	for _, m := range ms {
		for _, sc := range opt.Protocols {
			cands = append(cands, cand{m: m, sc: sc})
		}
	}

	total := len(cands)
	results := make([]Result, total)
	var done int
	var mu sync.Mutex

	sem := make(chan struct{}, opt.Parallel)
	var wg sync.WaitGroup
	client := &http.Client{Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		MaxIdleConnsPerHost:   4,
		ResponseHeaderTimeout: opt.MaxTime + 5*time.Second,
	}}

	for i, c := range cands {
		i, c := i, c
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				mu.Lock()
				results[i] = Result{Mirror: c.m, Scheme: c.sc, URL: baseURL(c.sc, c.m), Reason: "отменено"}
				done++
				d := done
				mu.Unlock()
				if progress != nil {
					progress(Progress{Done: d, Total: total, Res: results[i]})
				}
				return
			}
			defer func() { <-sem }()
			res := testOne(ctx, client, c.m, c.sc, relpaths, opt)
			mu.Lock()
			results[i] = res
			done++
			d := done
			mu.Unlock()
			if progress != nil {
				progress(Progress{Done: d, Total: total, Res: res})
			}
		}()
	}
	wg.Wait()

	return rank(results, opt.AllowStale)
}

func baseURL(scheme string, m mirrors.Mirror) string {
	return scheme + "://" + m.Host + m.DistDir
}

// FormatSpeed форматирует скорость из MB/s в выбранную единицу.
// Поддерживаемые unit: mbit (по умолчанию), mbs, kbit, kbs.
func FormatSpeed(mbs float64, unit string) string {
	v, label := SpeedValueLabel(mbs, unit)
	return fmt.Sprintf("%.2f %s", v, label)
}

// SpeedValueLabel возвращает значение и подпись единицы для скорости в MB/s.
func SpeedValueLabel(mbs float64, unit string) (float64, string) {
	switch unit {
	case "mbs":
		return mbs, "MB/s"
	case "kbit":
		return mbs * 8 * 1000, "Kbit/s"
	case "kbs":
		return mbs * 1000, "KB/s"
	default: // mbit
		return mbs * 8, "Mbit/s"
	}
}

// testOne проверяет одно зеркало+протокол:
// 1) полнота всех relpath (pkglist.classic.xz доступен),
// 2) свежесть по Last-Modified всех relpath,
// 3) скорость скачивания основного pkglist.classic.xz.
func testOne(ctx context.Context, client *http.Client, m mirrors.Mirror, scheme string, relpaths []string, opt Options) Result {
	base := baseURL(scheme, m)
	res := Result{Mirror: m, Scheme: scheme, URL: base}
	main := relpaths[0]

	// 1. Проверка полноты: все relpath должны иметь pkglist.classic.xz
	var lastMods []time.Time
	missingLM := false
	checkTimeout := opt.MaxTime
	if checkTimeout < 12*time.Second {
		checkTimeout = 12 * time.Second
	}
	for _, rp := range relpaths {
		u := base + "/" + rp + "/base/pkglist.classic.xz"
		ok, lm, reason := probeRange(ctx, client, u, checkTimeout)
		if !ok {
			res.Reason = fmt.Sprintf("нет секции %s (%s)", rp, reason)
			return res
		}
		if lm.IsZero() {
			missingLM = true
		} else {
			lastMods = append(lastMods, lm)
		}
	}
	res.Complete = true

	// 2. Свежесть по всем relpath
	if len(lastMods) == 0 || missingLM {
		res.FreshnessUnknown = true
	} else {
		minT, maxT := lastMods[0], lastMods[0]
		for _, t := range lastMods[1:] {
			if t.Before(minT) {
				minT = t
			}
			if t.After(maxT) {
				maxT = t
			}
		}
		if maxT.Sub(minT) > 24*time.Hour {
			res.FreshnessMismatch = true
		}
		// возраст считаем по самой старой секции (худший случай)
		res.OldestModTime = minT
		res.NewestModTime = maxT
		res.AgeHours = int(time.Since(minT).Hours())
		res.AgeHoursNewest = int(time.Since(maxT).Hours())
		if res.AgeHours > opt.MaxAgeHours {
			res.Stale = true
		}
	}

	// 3. Замер скорости
	speedURL := base + "/" + main + "/base/pkglist.classic.xz"
	bytes, conn, err := measureSpeed(ctx, client, speedURL, opt.MaxTime)
	if err != nil {
		res.Reason = err.Error()
		return res
	}
	if bytes.n == 0 {
		res.Reason = "не удалось скачать данные для замера"
		return res
	}
	secs := opt.MaxTime.Seconds()
	// measureSpeed returns actual elapsed; use it
	_ = secs
	res.Bytes = bytes.n
	res.ConnSec = conn
	elapsed := bytes.elapsed.Seconds()
	if elapsed <= 0 {
		elapsed = 0.001
	}
	res.SpeedMBs = float64(bytes.n) / (1024 * 1024) / elapsed
	res.OK = true
	return res
}

type speedResult struct {
	n       int64
	elapsed time.Duration
}

// probeRange делает лёгкий Range-запрос для проверки наличия файла и чтения Last-Modified.
func probeRange(ctx context.Context, client *http.Client, url string, timeout time.Duration) (bool, time.Time, string) {
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		return false, time.Time{}, err.Error()
	}
	req.Header.Set("Range", "bytes=0-0")
	req.Header.Set("User-Agent", "arm/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return false, time.Time{}, err.Error()
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != 200 && resp.StatusCode != 206 {
		return false, time.Time{}, fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	var lm time.Time
	if v := resp.Header.Get("Last-Modified"); v != "" {
		if t, err := http.ParseTime(v); err == nil {
			lm = t
		}
	}
	return true, lm, ""
}

const speedTestBytes int64 = 4 * 1024 * 1024 // фиксированный объём для сравнимости зеркал

// measureSpeed скачивает часть файла (до speedTestBytes или maxTime) и возвращает объём/время для расчёта MB/s.
// Используется Range-запрос для стабильности; если сервер игнорирует Range, чтение ограничивается локально.
func measureSpeed(ctx context.Context, client *http.Client, url string, maxTime time.Duration) (speedResult, float64, error) {
	reqCtx, cancel := context.WithTimeout(ctx, maxTime)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		return speedResult{}, 0, err
	}
	req.Header.Set("User-Agent", "arm/1.0")
	req.Header.Set("Range", fmt.Sprintf("bytes=0-%d", speedTestBytes-1))
	start := time.Now()
	resp, err := client.Do(req)
	conn := time.Since(start).Seconds()
	if err != nil {
		return speedResult{}, conn, fmt.Errorf("ошибка при замере скорости (%v)", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 && resp.StatusCode != 206 {
		io.Copy(io.Discard, resp.Body)
		return speedResult{}, conn, fmt.Errorf("ошибка при замере скорости (HTTP %d)", resp.StatusCode)
	}
	buf := make([]byte, 64*1024)
	var n int64
	limit := speedTestBytes
	for n < limit {
		want := len(buf)
		if rem := limit - n; rem < int64(want) {
			want = int(rem)
		}
		nr, er := resp.Body.Read(buf[:want])
		if nr > 0 {
			n += int64(nr)
		}
		if er != nil {
			if er == io.EOF {
				break
			}
			// context deadline is expected when maxTime hit
			if reqCtx.Err() != nil {
				break
			}
			return speedResult{n: n, elapsed: time.Since(start)}, conn, fmt.Errorf("ошибка при замере скорости (%v)", er)
		}
		if reqCtx.Err() != nil {
			break
		}
	}
	return speedResult{n: n, elapsed: time.Since(start)}, conn, nil
}

// rank фильтрует нерабочие/устаревшие (если !allowStale), дедуплицирует по хосту и сортирует по скорости.
func rank(results []Result, allowStale bool) []Result {
	// filter ok+complete (+stale policy)
	var ok []Result
	for _, r := range results {
		if !r.OK || !r.Complete {
			continue
		}
		if (r.Stale || r.FreshnessUnknown || r.FreshnessMismatch) && !allowStale {
			continue
		}
		ok = append(ok, r)
	}
	// dedup by host: keep faster; tie -> https
	byHost := map[string]Result{}
	order := []string{}
	for _, r := range ok {
		prev, exists := byHost[r.Mirror.Host]
		if !exists {
			byHost[r.Mirror.Host] = r
			order = append(order, r.Mirror.Host)
			continue
		}
		better := r.SpeedMBs > prev.SpeedMBs
		if r.SpeedMBs == prev.SpeedMBs && r.Scheme == "https" && prev.Scheme != "https" {
			better = true
		}
		if better {
			byHost[r.Mirror.Host] = r
		}
	}
	out := make([]Result, 0, len(order))
	for _, h := range order {
		out = append(out, byHost[h])
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SpeedMBs == out[j].SpeedMBs {
			return out[i].ConnSec < out[j].ConnSec
		}
		return out[i].SpeedMBs > out[j].SpeedMBs
	})
	return out
}

// AllResults returns all raw results (including failed) sorted by ok then speed, for display.
func AllResults(results []Result) []Result {
	out := append([]Result(nil), results...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].OK != out[j].OK {
			return out[i].OK
		}
		if out[i].SpeedMBs == out[j].SpeedMBs {
			return out[i].Mirror.Host < out[j].Mirror.Host
		}
		return out[i].SpeedMBs > out[j].SpeedMBs
	})
	return out
}

// DedupForDisplay keeps best result per host (for UI list), including failures.
func DedupForDisplay(results []Result) []Result {
	type key struct{ host string }
	best := map[string]Result{}
	order := []string{}
	for _, r := range results {
		h := r.Mirror.Host
		prev, ok := best[h]
		if !ok {
			best[h] = r
			order = append(order, h)
			continue
		}
		if betterForDisplay(r, prev) {
			best[h] = r
		}
	}
	out := make([]Result, 0, len(order))
	for _, h := range order {
		out = append(out, best[h])
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].OK != out[j].OK {
			return out[i].OK
		}
		if out[i].SpeedMBs == out[j].SpeedMBs {
			return out[i].Mirror.Host < out[j].Mirror.Host
		}
		return out[i].SpeedMBs > out[j].SpeedMBs
	})
	return out
}

// betterForDisplay выбирает лучший результат для отображения одного хоста.
func betterForDisplay(a, b Result) bool {
	if a.OK != b.OK {
		return a.OK
	}
	if a.SpeedMBs != b.SpeedMBs {
		return a.SpeedMBs > b.SpeedMBs
	}
	if a.Scheme == "https" && b.Scheme != "https" {
		return true
	}
	return false
}

// CheckAlive быстро проверяет, что зеркала отдают pkglist.classic.xz для всех relpath.
func CheckAlive(ctx context.Context, urls, relpaths []string, timeout time.Duration) (alive []string, failed map[string]string) {
	if timeout <= 0 {
		timeout = 12 * time.Second
	}
	client := &http.Client{Timeout: timeout + 5*time.Second}
	failed = map[string]string{}
	for _, u := range urls {
		okAll := true
		var reason string
		for _, rp := range relpaths {
			ok, _, r := probeRange(ctx, client, strings.TrimRight(u, "/")+"/"+rp+"/base/pkglist.classic.xz", timeout)
			if !ok {
				okAll = false
				reason = rp + ": " + r
				break
			}
		}
		if okAll {
			alive = append(alive, u)
		} else {
			failed[u] = reason
		}
	}
	return alive, failed
}
