package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/go-ping/ping"
)

const (
	maxTargets  = 6
	minInterval = 100 * time.Millisecond
	maxInterval = 10 * time.Second
)

// ANSI颜色代码（用于终端高亮显示）
var (
	colorReset      = "\033[0m"   // 重置颜色
	colorBoldRed    = "\033[1;31m" // 粗体红色（用于timeout）
	colorBoldYellow = "\033[1;33m" // 粗体橘黄色（用于超过阈值）
)

// initColorSupport 检测Windows终端类型并设置颜色支持
func initColorSupport() {
	if runtime.GOOS == "windows" {
		// Windows 10 1511+ 和 PowerShell 5.1+ 都支持ANSI颜色
		// 采用保守策略：只在明确检测到传统CMD且不在支持ANSI的终端中时禁用颜色
		
		// 检查是否是Windows Terminal（支持ANSI）
		_, isWindowsTerminal := os.LookupEnv("WT_SESSION")
		
		// 检查是否是ConEmu（支持ANSI）
		_, isConEmu := os.LookupEnv("ConEmuANSI")
		
		// 检查是否是PowerShell（通过检查PSModulePath和PSHOME）
		_, hasPSModulePath := os.LookupEnv("PSModulePath")
		_, hasPSHOME := os.LookupEnv("PSHOME")
		isPowerShell := hasPSModulePath || hasPSHOME
		
		// 如果明确是PowerShell或在支持ANSI的终端中，启用颜色
		if isPowerShell || isWindowsTerminal || isConEmu {
			// 保持颜色支持
			return
		}
		
		// 检查COMSPEC环境变量（传统CMD设置这个）
		comspec := os.Getenv("COMSPEC")
		isCmd := comspec != "" && strings.Contains(strings.ToLower(comspec), "cmd.exe")
		
		// 只有在明确是CMD且不在支持ANSI的终端中时，才禁用颜色
		// 现代Windows 10+的CMD也支持ANSI（如果启用VirtualTerminalLevel），
		// 但为了兼容性，保守地禁用颜色
		if isCmd {
			// 传统CMD可能不支持ANSI颜色，禁用颜色
			colorReset = ""
			colorBoldRed = ""
			colorBoldYellow = ""
		}
		// 其他情况（包括不确定的情况）保持默认（支持颜色）
	}
}

type PingResult struct {
	Target    string
	Seq       int
	Success   bool
	RTT       time.Duration
	Timestamp time.Time
}

type PingStats struct {
	Target   string
	Sent     int
	Received int
	Lost     int
	MinRTT   time.Duration
	MaxRTT   time.Duration
	AvgRTT   time.Duration
}

type PingWorker struct {
	target    string
	interval  time.Duration
	timeout   time.Duration
	size      int
	duration  time.Duration
	results   chan PingResult
	displayMu *sync.Mutex
	pinger    *ping.Pinger
}

func NewPingWorker(target string, interval, timeout time.Duration, size int, duration time.Duration, results chan PingResult, displayMu *sync.Mutex) (*PingWorker, error) {
	pinger, err := ping.NewPinger(target)
	if err != nil {
		return nil, err
	}

	pinger.Interval = interval
	// Timeout设置为duration，让ping库在duration后停止
	// 注意：ping库的Timeout是总体超时时间
	pinger.Timeout = duration
	pinger.Size = size
	pinger.SetPrivileged(true)

	return &PingWorker{
		target:    target,
		interval:  interval,
		timeout:   timeout,
		size:      size,
		duration:  duration,
		results:   results,
		displayMu: displayMu,
		pinger:    pinger,
	}, nil
}

func (pw *PingWorker) run(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	pw.pinger.OnRecv = func(pkt *ping.Packet) {
		result := PingResult{
			Target:    pw.target,
			Seq:       pkt.Seq,
			Success:   true,
			RTT:       pkt.Rtt,
			Timestamp: time.Now(),
		}
		pw.results <- result
	}

	ctxWithTimeout, cancel := context.WithTimeout(ctx, pw.duration)
	defer cancel()

	done := make(chan bool, 1)
	go func() {
		err := pw.pinger.Run()
		if err != nil {
			// 忽略错误
		}
		done <- true
	}()

	select {
	case <-ctxWithTimeout.Done():
		pw.pinger.Stop()
		<-done
	case <-ctx.Done():
		pw.pinger.Stop()
		<-done
	case <-done:
	}
}

func (pw *PingWorker) GetStats() *PingStats {
	stats := pw.pinger.Statistics()
	
	return &PingStats{
		Target:   pw.target,
		Sent:     stats.PacketsSent,
		Received: stats.PacketsRecv,
		Lost:     stats.PacketsSent - stats.PacketsRecv,
		MinRTT:   stats.MinRtt,
		MaxRTT:   stats.MaxRtt,
		AvgRTT:   stats.AvgRtt,
	}
}

type resultDisplayState struct {
	resultsByTarget map[string]map[int]PingResult
	firstResultTime map[int]time.Time // seq -> 第一个结果的时间
	nextDisplaySeq  int
	mu              sync.Mutex
	timeout         time.Duration
	thresholds      map[string]float64 // target -> threshold in ms
}

func newResultDisplayState(targets []string, timeout time.Duration, thresholds map[string]float64) *resultDisplayState {
	state := &resultDisplayState{
		resultsByTarget: make(map[string]map[int]PingResult),
		firstResultTime: make(map[int]time.Time),
		nextDisplaySeq:  0,
		timeout:         timeout,
		thresholds:      thresholds,
	}
	
	for _, target := range targets {
		state.resultsByTarget[target] = make(map[int]PingResult)
	}
	
	return state
}

func (state *resultDisplayState) addResult(result PingResult) {
	state.mu.Lock()
	defer state.mu.Unlock()
	
	if result.Success {
		state.resultsByTarget[result.Target][result.Seq] = result
		// 记录每个seq的第一个结果时间
		if _, exists := state.firstResultTime[result.Seq]; !exists {
			state.firstResultTime[result.Seq] = result.Timestamp
		}
	}
}

func (state *resultDisplayState) displayNext(displayMu *sync.Mutex, targets []string, targetOrder map[string]int) bool {
	state.mu.Lock()
	defer state.mu.Unlock()
	
	// 检查nextDisplaySeq是否有第一个结果，以及是否已经超过超时时间
	firstTime, hasFirstResult := state.firstResultTime[state.nextDisplaySeq]
	now := time.Now()
	
	// 如果没有第一个结果，检查是否有更大的seq的结果
	maxSeqOverall := -1
	for target := range state.resultsByTarget {
		for seq := range state.resultsByTarget[target] {
			if seq > maxSeqOverall {
				maxSeqOverall = seq
			}
		}
	}
	
	// 如果nextDisplaySeq超过最大seq，不再显示
	if state.nextDisplaySeq > maxSeqOverall && !hasFirstResult {
		return false
	}
	
	// 如果有第一个结果，检查是否已经超过超时时间
	shouldDisplay := false
	if hasFirstResult {
		elapsed := now.Sub(firstTime)
		if elapsed >= state.timeout {
			shouldDisplay = true
		}
	} else if maxSeqOverall >= state.nextDisplaySeq {
		// 虽然没有nextDisplaySeq的结果，但有更大的seq，说明nextDisplaySeq应该已经发送过了
		// 等待一段时间后再显示
		shouldDisplay = true
	}
	
	if !shouldDisplay {
		return false
	}

	// 收集所有target的nextDisplaySeq状态
	groupResults := make([]PingResult, 0, len(targets))
	
	for _, target := range targets {
		if result, exists := state.resultsByTarget[target][state.nextDisplaySeq]; exists {
			// 有结果
			groupResults = append(groupResults, result)
			delete(state.resultsByTarget[target], state.nextDisplaySeq)
		} else {
			// 没有结果，标记为超时
			groupResults = append(groupResults, PingResult{
				Target:    target,
				Seq:       state.nextDisplaySeq,
				Success:   false,
				Timestamp: now,
			})
		}
	}

	// 删除firstResultTime记录
	delete(state.firstResultTime, state.nextDisplaySeq)

	// 按照输入顺序排序
	sort.Slice(groupResults, func(i, j int) bool {
		return targetOrder[groupResults[i].Target] < targetOrder[groupResults[j].Target]
	})

	minTime := now
	for _, r := range groupResults {
		if r.Success && r.Timestamp.Before(minTime) {
			minTime = r.Timestamp
		}
	}

	displayMu.Lock()
	timestamp := minTime.Format("15:04:05.000")
	fmt.Printf("[%s] seq=%d ", timestamp, state.nextDisplaySeq)
	
	for i, result := range groupResults {
		if i > 0 {
			fmt.Print(" ")
		}
		if result.Success {
			rttMs := float64(result.RTT.Nanoseconds()) / 1e6
			threshold, hasThreshold := state.thresholds[result.Target]
			if hasThreshold && threshold > 0 && rttMs > threshold {
				// 超过阈值，使用橘黄色显示
				fmt.Printf("%s%s time=%.2fms%s", colorBoldYellow, result.Target, rttMs, colorReset)
			} else {
				// 正常显示
				fmt.Printf("%s time=%.2fms", result.Target, rttMs)
			}
		} else {
			// timeout保持红色
			fmt.Printf("%s%s timeout%s", colorBoldRed, result.Target, colorReset)
		}
	}
	fmt.Println()
	displayMu.Unlock()

	state.nextDisplaySeq++
	return true
}

func (state *resultDisplayState) displayRemaining(displayMu *sync.Mutex, targets []string, workers []*PingWorker, targetOrder map[string]int) {
	state.mu.Lock()
	defer state.mu.Unlock()
	
	// 获取每个target发送的最大seq
	maxSentSeqByTarget := make(map[string]int)
	for i, target := range targets {
		stats := workers[i].GetStats()
		maxSentSeqByTarget[target] = stats.Sent - 1
	}

	maxSeq := -1
	for _, target := range targets {
		maxSent := maxSentSeqByTarget[target]
		if maxSent > maxSeq {
			maxSeq = maxSent
		}
	}

	now := time.Now()
	
	// 显示所有缺失的seq
	for seq := state.nextDisplaySeq; seq <= maxSeq; seq++ {
		groupResults := make([]PingResult, 0, len(targets))
		
		// 确保所有target都显示，即使某些target的maxSentSeq小于当前seq
		for _, target := range targets {
			if seq <= maxSentSeqByTarget[target] {
				// 这个target应该发送了这个seq
				if result, exists := state.resultsByTarget[target][seq]; exists {
					groupResults = append(groupResults, result)
				} else {
					groupResults = append(groupResults, PingResult{
						Target:    target,
						Seq:       seq,
						Success:   false,
						Timestamp: now,
					})
				}
			}
		}

		// 只有当至少有一个target发送了这个seq时才显示
		if len(groupResults) > 0 {
			sort.Slice(groupResults, func(i, j int) bool {
				return targetOrder[groupResults[i].Target] < targetOrder[groupResults[j].Target]
			})

			minTime := now
			for _, r := range groupResults {
				if r.Success && r.Timestamp.Before(minTime) {
					minTime = r.Timestamp
				}
			}

			displayMu.Lock()
			timestamp := minTime.Format("15:04:05.000")
			fmt.Printf("[%s] seq=%d ", timestamp, seq)
			
			for i, result := range groupResults {
				if i > 0 {
					fmt.Print(" ")
				}
				if result.Success {
					rttMs := float64(result.RTT.Nanoseconds()) / 1e6
					threshold, hasThreshold := state.thresholds[result.Target]
					if hasThreshold && threshold > 0 && rttMs > threshold {
						// 超过阈值，使用橘黄色显示
						fmt.Printf("%s%s time=%.2fms%s", colorBoldYellow, result.Target, rttMs, colorReset)
					} else {
						// 正常显示
						fmt.Printf("%s time=%.2fms", result.Target, rttMs)
					}
				} else {
					// timeout保持红色
					fmt.Printf("%s%s timeout%s", colorBoldRed, result.Target, colorReset)
				}
			}
			fmt.Println()
			displayMu.Unlock()
		}
	}
}

func displayResultsGrouped(resultsChan chan PingResult, displayMu *sync.Mutex, targets []string, interval, timeout time.Duration, ctx context.Context, state *resultDisplayState, targetOrder map[string]int) {
	checkInterval := timeout / 4 // 检查间隔设为timeout的1/4
	if checkInterval < 25*time.Millisecond {
		checkInterval = 25 * time.Millisecond
	}
	checkTicker := time.NewTicker(checkInterval)
	defer checkTicker.Stop()

	// 收集结果
	go func() {
		for {
			select {
			case result, ok := <-resultsChan:
				if !ok {
					return
				}
				state.addResult(result)
			case <-ctx.Done():
				return
			}
		}
	}()

	// 显示结果
	for {
		select {
		case <-checkTicker.C:
			state.displayNext(displayMu, targets, targetOrder)
		case <-ctx.Done():
			return
		}
	}
}

func displayStats(allStats []*PingStats) {
	fmt.Println("\n--- Ping Statistics ---")
	for _, stats := range allStats {
		fmt.Printf("\n%s:\n", stats.Target)
		if stats.Sent > 0 {
			lossPercent := float64(stats.Lost) / float64(stats.Sent) * 100
			fmt.Printf("  Packets: Sent = %d, Received = %d, Lost = %d (%.1f%% loss)\n",
				stats.Sent, stats.Received, stats.Lost, lossPercent)

			if stats.Received > 0 {
				fmt.Printf("  Round-trip times:\n")
				fmt.Printf("    Min = %.2fms, Max = %.2fms, Avg = %.2fms\n",
					float64(stats.MinRTT.Nanoseconds())/1e6,
					float64(stats.MaxRTT.Nanoseconds())/1e6,
					float64(stats.AvgRTT.Nanoseconds())/1e6)
			}
		} else {
			fmt.Printf("  No packets sent\n")
		}
	}
}

func main() {
	// 初始化颜色支持（检测Windows shell类型）
	initColorSupport()
	
	var (
		intervalStr  = flag.String("i", "1s", "Ping interval (0.1s-10s)")
		size         = flag.Int("s", 56, "Ping packet size")
		durationStr  = flag.String("t", "10s", "Ping duration")
		thresholdStr = flag.String("threshold", "", "Thresholds in ms for each target (comma-separated, e.g., 0,0,10,0,5)")
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <target1> [target2] ... [target6]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s -i 1s -s 64 -t 30s 8.8.8.8 1.1.1.1\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -i 0.5s -t 60s google.com baidu.com\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --threshold 0,0,10,0,5 -i 1s -t 10s 8.8.8.8 1.1.1.1 114.114.114.114 192.168.1.1\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nNotes:\n")
		fmt.Fprintf(os.Stderr, "  - On Linux, this program may require root privileges for ICMP ping.\n")
		if runtime.GOOS == "windows" {
			fmt.Fprintf(os.Stderr, "  - On Windows PowerShell, use quotes for threshold values: --threshold \"72,114,0,0,10\"\n")
			fmt.Fprintf(os.Stderr, "    or use equals syntax: --threshold=72,114,0,0,10\n")
		}
	}
	flag.Parse()

	targets := flag.Args()
	if len(targets) == 0 {
		fmt.Fprintf(os.Stderr, "Error: at least one target (IP or domain) is required\n")
		flag.Usage()
		os.Exit(1)
	}

	if len(targets) > maxTargets {
		fmt.Fprintf(os.Stderr, "Error: maximum %d targets allowed, but %d targets provided: %v\n", maxTargets, len(targets), targets)
		os.Exit(1)
	}

	interval, err := time.ParseDuration(*intervalStr)
	if err != nil || interval < minInterval || interval > maxInterval {
		fmt.Fprintf(os.Stderr, "Error: interval must be between 0.1s and 10s\n")
		os.Exit(1)
	}

	timeout := interval

	duration, err := time.ParseDuration(*durationStr)
	if err != nil || duration <= 0 {
		fmt.Fprintf(os.Stderr, "Error: duration must be a positive duration (e.g., 10s, 1m)\n")
		os.Exit(1)
	}

	if *size < 0 {
		fmt.Fprintf(os.Stderr, "Error: packet size must be non-negative\n")
		os.Exit(1)
	}

	// 解析threshold参数
	thresholds := make(map[string]float64)
	if *thresholdStr != "" {
		thresholdValues := strings.Split(*thresholdStr, ",")
		for i, val := range thresholdValues {
			if i < len(targets) {
				val = strings.TrimSpace(val)
				if val != "" && val != "0" {
					threshold, err := strconv.ParseFloat(val, 64)
					if err != nil {
						fmt.Fprintf(os.Stderr, "Error: invalid threshold value '%s' for target %d: %v\n", val, i+1, err)
						os.Exit(1)
					}
					if threshold > 0 {
						thresholds[targets[i]] = threshold
					}
				}
			}
		}
	}

	fmt.Printf("Parallel Ping Tool\n")
	fmt.Printf("Targets: %v\n", targets)
	fmt.Printf("Interval: %v, Timeout: %v, Size: %d bytes, Duration: %v\n", interval, timeout, *size, duration)
	if len(thresholds) > 0 {
		fmt.Printf("Thresholds: ")
		for i, target := range targets {
			if i > 0 {
				fmt.Print(", ")
			}
			if threshold, exists := thresholds[target]; exists {
				fmt.Printf("%s=%.0fms", target, threshold)
			} else {
				fmt.Print("0")
			}
		}
		fmt.Println()
	}
	fmt.Println()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n\nInterrupted by user")
		cancel()
	}()

	results := make(chan PingResult, 100)
	displayMu := &sync.Mutex{}
	state := newResultDisplayState(targets, timeout, thresholds)
	
	// 创建target顺序映射
	targetOrder := make(map[string]int)
	for i, target := range targets {
		targetOrder[target] = i
	}

	var workers []*PingWorker
	var wg sync.WaitGroup

	for _, target := range targets {
		worker, err := NewPingWorker(target, interval, timeout, *size, duration, results, displayMu)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating pinger for %s: %v\n", target, err)
			os.Exit(1)
		}
		workers = append(workers, worker)
		wg.Add(1)
		go worker.run(ctx, &wg)
	}

	var displayWg sync.WaitGroup
	displayWg.Add(1)
	go func() {
		defer displayWg.Done()
		displayResultsGrouped(results, displayMu, targets, interval, timeout, ctx, state, targetOrder)
	}()

	wg.Wait()
	time.Sleep(500 * time.Millisecond)
	close(results)
	
	time.Sleep(500 * time.Millisecond)
	cancel()
	displayWg.Wait()

	// 显示剩余结果
	state.displayRemaining(displayMu, targets, workers, targetOrder)

	var allStats []*PingStats
	for _, worker := range workers {
		allStats = append(allStats, worker.GetStats())
	}

	displayStats(allStats)
}
