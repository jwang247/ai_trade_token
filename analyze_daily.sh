#!/bin/bash
# 每日交易总结报告生成脚本

cd "$(dirname "$0")"
go run << 'EOF'
package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func main() {
	logDir := "decision_logs/virtual_trader"
	files, _ := filepath.Glob(logDir + "/*.json")
	sort.Strings(files)

	if len(files) == 0 {
		fmt.Println("❌ 未找到日志文件")
		return
	}

	type Record struct {
		Timestamp   string `json:"timestamp"`
		CycleNumber int    `json:"cycle_number"`
		CotTrace    string `json:"cot_trace"`
		AccountState struct {
			TotalBalance          float64 `json:"total_balance"`
			TotalUnrealizedProfit float64 `json:"total_unrealized_profit"`
			PositionCount         int     `json:"position_count"`
		} `json:"account_state"`
		Decisions []struct {
			Action    string  `json:"action"`
			Symbol    string  `json:"symbol"`
			Reasoning string  `json:"reasoning"`
			Price     float64 `json:"price"`
			Quantity  float64 `json:"quantity"`
			Leverage  int     `json:"leverage"`
		} `json:"decisions"`
		CandidateCoins []string `json:"candidate_coins"`
	}

	var records []Record
	initialBalance := 10000.0
	
	for _, file := range files {
		data, _ := ioutil.ReadFile(file)
		var record Record
		if json.Unmarshal(data, &record) == nil {
			records = append(records, record)
		}
	}

	var startTime, endTime time.Time
	if len(records) > 0 {
		startTime, _ = time.Parse(time.RFC3339, records[0].Timestamp)
		endTime, _ = time.Parse(time.RFC3339, records[len(records)-1].Timestamp)
	}
	
	runtime := endTime.Sub(startTime).Round(time.Minute)

	fmt.Println()
	fmt.Println("════════════════════════════════════════════════════════════════════════")
	fmt.Println("                    📊 今日交易总结报告 - Virtual Trader")
	fmt.Println("════════════════════════════════════════════════════════════════════════")
	fmt.Println()

	fmt.Println("📅 交易日期")
	fmt.Println("────────────────────────────────────────────────────────────────────────")
	if len(records) > 0 {
		dateStr := startTime.Format("2006年01月02日")
		fmt.Printf("   日期: %s\n", dateStr)
		fmt.Printf("   开始时间: %s\n", startTime.Format("15:04:05"))
		fmt.Printf("   结束时间: %s\n", endTime.Format("15:04:05"))
		fmt.Printf("   运行时长: %s\n", runtime.String())
		fmt.Printf("   决策周期: %d 个\n", len(records))
		if runtime.Minutes() > 0 {
			fmt.Printf("   平均间隔: %.1f分钟\n", runtime.Minutes()/float64(len(records)))
		}
	}
	fmt.Println()

	fmt.Println("💰 账户表现")
	fmt.Println("────────────────────────────────────────────────────────────────────────")
	lastBalance := initialBalance
	if len(records) > 0 {
		lastBalance = records[len(records)-1].AccountState.TotalBalance
	}
	totalPnL := lastBalance - initialBalance
	totalPnLPct := (totalPnL / initialBalance) * 100
	
	fmt.Printf("  初始余额:     %12.2f USDT\n", initialBalance)
	fmt.Printf("  当前余额:     %12.2f USDT\n", lastBalance)
	fmt.Printf("  盈亏金额:     %+12.2f USDT\n", totalPnL)
	fmt.Printf("  盈亏比例:     %+12.2f%%\n", totalPnLPct)
	fmt.Println()

	fmt.Println("📈 决策统计")
	fmt.Println("────────────────────────────────────────────────────────────────────────")
	stats := map[string]int{"wait": 0, "open_long": 0, "open_short": 0, "close_long": 0, "close_short": 0, "hold": 0}
	
	for _, record := range records {
		for _, decision := range record.Decisions {
			action := decision.Action
			if action == "" {
				action = "wait"
			}
			stats[action]++
		}
	}
	
	totalWait := stats["wait"]
	totalOpen := stats["open_long"] + stats["open_short"]
	totalClose := stats["close_long"] + stats["close_short"]
	
	fmt.Printf("  观望等待 (wait):        %4d 次  (%.1f%%)\n", totalWait, float64(totalWait)/float64(len(records))*100)
	fmt.Printf("  开多仓 (open_long):     %4d 次\n", stats["open_long"])
	fmt.Printf("  开空仓 (open_short):    %4d 次\n", stats["open_short"])
	fmt.Printf("  平多仓 (close_long):    %4d 次\n", stats["close_long"])
	fmt.Printf("  平空仓 (close_short):   %4d 次\n", stats["close_short"])
	fmt.Printf("  持有 (hold):            %4d 次\n", stats["hold"])
	fmt.Printf("  总决策次数:             %4d 次\n", len(records))
	fmt.Println()

	fmt.Println("🧠 AI策略分析")
	fmt.Println("────────────────────────────────────────────────────────────────────────")
	if len(records) > 0 {
		lastRecord := records[len(records)-1]
		cotLines := strings.Split(lastRecord.CotTrace, "\n")
		
		fmt.Println("  【决策逻辑】")
		foundKeyInfo := false
		for _, line := range cotLines {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "```") && !strings.HasPrefix(line, "**思维链") && !strings.HasPrefix(line, "**决策") {
				if strings.Contains(line, "夏普") || strings.Contains(line, "信号") || strings.Contains(line, "观望") || 
				   strings.Contains(line, "等待") || strings.Contains(line, "置信度") || strings.Contains(line, "质量") {
					fmt.Printf("    %s\n", line)
					foundKeyInfo = true
				}
			}
		}
		
		if !foundKeyInfo {
			fmt.Println("    • 系统刚启动，数据积累不足")
			fmt.Println("    • 等待更多周期数据后再寻找高质量交易机会")
			fmt.Println("    • 严格遵守\"宁可错过，不做低质量交易\"原则")
		}
	}
	fmt.Println()
	
	fmt.Println("🎯 策略总结")
	fmt.Println("────────────────────────────────────────────────────────────────────────")
	if totalOpen == 0 {
		fmt.Println("  ✓ 今日策略：完全观望模式")
		fmt.Println("  ✓ AI判断：市场缺乏明确的高置信度交易信号")
		fmt.Println("  ✓ 特点：严格遵守\"宁可错过，不做低质量交易\"原则")
		fmt.Println("  ✓ 符合系统设计的夏普比率最大化目标")
		fmt.Printf("  ✓ 观望率：%.1f%% (%d/%d次决策)\n", float64(totalWait)/float64(len(records))*100, totalWait, len(records))
	} else {
		fmt.Printf("  ✓ 今日共执行 %d 次交易\n", totalOpen)
		fmt.Printf("  ✓ 平仓交易 %d 次\n", totalClose)
		fmt.Println("  ✓ AI根据市场信号进行了交易决策")
	}
	fmt.Println()
	
	if len(records) > 0 {
		lastRecord := records[len(records)-1]
		if lastRecord.AccountState.PositionCount > 0 {
			fmt.Println("📈 当前持仓状态")
			fmt.Println("────────────────────────────────────────────────────────────────────────")
			fmt.Printf("  持仓数量:          %d 个\n", lastRecord.AccountState.PositionCount)
			fmt.Printf("  未实现盈亏:        %+.2f USDT\n", lastRecord.AccountState.TotalUnrealizedProfit)
			fmt.Println()
		}
		
		if len(lastRecord.CandidateCoins) > 0 {
			fmt.Println("📊 当前市场观察")
			fmt.Println("────────────────────────────────────────────────────────────────────────")
			fmt.Printf("  候选币种数量:      %d 个\n", len(lastRecord.CandidateCoins))
			fmt.Printf("  候选币种:          %s\n", strings.Join(lastRecord.CandidateCoins, ", "))
			fmt.Println()
		}
	}

	fmt.Println("════════════════════════════════════════════════════════════════════════")
}
EOF
chmod +x analyze_daily.sh
echo "✅ 分析脚本已保存为 analyze_daily.sh"
