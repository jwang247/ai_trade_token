package trader

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"nofx/market"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// MockTrader 本地模拟交易器（完全本地，无需连接任何交易所）
type MockTrader struct {
	ctx            context.Context
	balance        float64
	available      float64
	positions      map[string]*MockPosition
	mu             sync.RWMutex
	initialBalance float64
	traderID       string
	stateFile      string
}

// MockPosition 模拟持仓
type MockPosition struct {
	Symbol      string
	Side        string
	EntryPrice  float64
	MarkPrice   float64
	Quantity    float64
	Leverage    int
	EntryTime   time.Time
}

// MockState 持久化状态结构
type MockState struct {
	Balance        float64                 `json:"balance"`
	Available      float64                 `json:"available"`
	InitialBalance float64                 `json:"initial_balance"`
	Positions      map[string]*MockPosition `json:"positions"`
	LastUpdate     string                   `json:"last_update"`
}

// NewMockTrader 创建Mock交易器
func NewMockTrader(traderID string, initialBalance float64) (*MockTrader, error) {
	// 创建状态文件路径
	stateDir := "state"
	stateFile := filepath.Join(stateDir, traderID+".json")
	
	trader := &MockTrader{
		ctx:            context.Background(),
		balance:        initialBalance,
		available:      initialBalance,
		initialBalance: initialBalance,
		positions:      make(map[string]*MockPosition),
		traderID:       traderID,
		stateFile:      stateFile,
	}
	
	// 尝试加载已有状态
	if err := trader.loadState(); err != nil {
		log.Printf("⚠️ 加载状态失败（将使用初始余额）: %v", err)
		log.Printf("✓ Mock交易器初始化成功（本地模拟模式）")
		log.Printf("  初始余额: %.2f USDT", initialBalance)
	} else {
		log.Printf("✓ Mock交易器初始化成功（已加载持久化状态）")
		log.Printf("  当前余额: %.2f USDT", trader.balance)
		log.Printf("  可用余额: %.2f USDT", trader.available)
		log.Printf("  持仓数量: %d 个", len(trader.positions))
	}
	
	// 确保状态目录存在
	if err := os.MkdirAll(stateDir, 0755); err != nil {
		log.Printf("⚠️ 创建状态目录失败: %v", err)
	}
	
	return trader, nil
}

// loadState 从文件加载状态
func (t *MockTrader) loadState() error {
	data, err := os.ReadFile(t.stateFile)
	if err != nil {
		return err // 文件不存在是正常的
	}
	
	var state MockState
	if err := json.Unmarshal(data, &state); err != nil {
		return fmt.Errorf("解析状态文件失败: %w", err)
	}
	
	t.mu.Lock()
	defer t.mu.Unlock()
	
	t.balance = state.Balance
	t.available = state.Available
	t.initialBalance = state.InitialBalance
	t.positions = state.Positions
	
	// 如果没有positions，初始化为空map
	if t.positions == nil {
		t.positions = make(map[string]*MockPosition)
	}
	
	// 恢复持仓的时间字段（JSON序列化时丢失）
	now := time.Now()
	for _, pos := range t.positions {
		if pos.EntryTime.IsZero() {
			pos.EntryTime = now
		}
	}
	
	log.Printf("  📂 状态文件: %s", t.stateFile)
	log.Printf("  🕐 上次更新: %s", state.LastUpdate)
	
	return nil
}

// saveState 保存状态到文件
func (t *MockTrader) saveState() error {
	t.mu.RLock()
	defer t.mu.RUnlock()
	
	state := MockState{
		Balance:        t.balance,
		Available:      t.available,
		InitialBalance: t.initialBalance,
		Positions:      t.positions,
		LastUpdate:     time.Now().Format(time.RFC3339),
	}
	
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化状态失败: %w", err)
	}
	
	// 确保目录存在
	dir := filepath.Dir(t.stateFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}
	
	// 写入临时文件，然后原子性移动
	tmpFile := t.stateFile + ".tmp"
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return fmt.Errorf("写入状态文件失败: %w", err)
	}
	
	if err := os.Rename(tmpFile, t.stateFile); err != nil {
		return fmt.Errorf("重命名状态文件失败: %w", err)
	}
	
	return nil
}

// GetBalance 获取账户余额
func (t *MockTrader) GetBalance() (map[string]interface{}, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	// 计算未实现盈亏
	totalUnrealized := 0.0
	for _, pos := range t.positions {
		pnl := t.calculateUnrealizedPnL(pos)
		totalUnrealized += pnl
	}

	result := make(map[string]interface{})
	result["totalWalletBalance"] = t.balance
	result["availableBalance"] = t.available
	result["totalUnrealizedProfit"] = totalUnrealized

	log.Printf("✓ Mock账户: 余额=%.2f, 可用=%.2f, 未实现盈亏=%.2f", 
		t.balance, t.available, totalUnrealized)

	return result, nil
}

// GetPositions 获取所有持仓
func (t *MockTrader) GetPositions() ([]map[string]interface{}, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	var result []map[string]interface{}
	for key, pos := range t.positions {
		// 获取最新市场价格并更新markPrice
		currentPrice, err := t.getCurrentPrice(pos.Symbol)
		if err != nil {
			log.Printf("  ⚠️ 获取%s价格失败: %v，使用旧价格", pos.Symbol, err)
			currentPrice = pos.MarkPrice
		} else {
			pos.MarkPrice = currentPrice // 更新持仓的markPrice
		}
		
		pnl := t.calculateUnrealizedPnL(pos)
		
		posMap := make(map[string]interface{})
		posMap["symbol"] = pos.Symbol
		posMap["side"] = pos.Side
		posMap["entryPrice"] = pos.EntryPrice
		posMap["markPrice"] = pos.MarkPrice
		posMap["positionAmt"] = pos.Quantity
		posMap["leverage"] = float64(pos.Leverage)
		posMap["unRealizedProfit"] = pnl
		
		// 计算强平价（简化：假设强平在入场价±10%）
		if pos.Side == "long" {
			posMap["liquidationPrice"] = pos.EntryPrice * 0.9
		} else {
			posMap["liquidationPrice"] = pos.EntryPrice * 1.1
		}

		result = append(result, posMap)
		log.Printf("  📊 Mock持仓: %s %s %.4f@%.2f (当前价:%.2f, 盈亏:%.2f)", 
			key, pos.Side, pos.Quantity, pos.EntryPrice, pos.MarkPrice, pnl)
	}

	return result, nil
}

// getCurrentPrice 获取当前价格（不使用锁，内部方法）
func (t *MockTrader) getCurrentPrice(symbol string) (float64, error) {
	data, err := market.Get(symbol)
	if err != nil {
		return 0, err
	}
	return data.CurrentPrice, nil
}

// OpenLong 开多仓
func (t *MockTrader) OpenLong(symbol string, quantity float64, leverage int) (map[string]interface{}, error) {
	return t.openPosition(symbol, "long", quantity, leverage)
}

// OpenShort 开空仓
func (t *MockTrader) OpenShort(symbol string, quantity float64, leverage int) (map[string]interface{}, error) {
	return t.openPosition(symbol, "short", quantity, leverage)
}

func (t *MockTrader) openPosition(symbol, side string, quantity float64, leverage int) (map[string]interface{}, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	// 获取市场价格
	price, err := t.GetMarketPrice(symbol)
	if err != nil {
		return nil, err
	}

	// 计算所需保证金
	positionValue := quantity * price
	marginRequired := positionValue / float64(leverage)

	// 检查可用余额
	if marginRequired > t.available {
		return nil, fmt.Errorf("余额不足: 需要%.2f USDT，可用%.2f USDT", marginRequired, t.available)
	}

	// 创建持仓
	key := symbol + "_" + side
	pos := &MockPosition{
		Symbol:     symbol,
		Side:       side,
		EntryPrice: price,
		MarkPrice:  price,
		Quantity:   quantity,
		Leverage:   leverage,
		EntryTime:  time.Now(),
	}

	t.positions[key] = pos
	t.available -= marginRequired
	
	// 保存状态
	if err := t.saveState(); err != nil {
		log.Printf("⚠️ 保存状态失败: %v", err)
	}

	result := make(map[string]interface{})
	result["orderId"] = int(time.Now().Unix())
	result["symbol"] = symbol
	result["status"] = "FILLED"

	log.Printf("✓ Mock开仓成功: %s %s %.4f@%.2f (杠杆%dx, 保证金%.2f)", 
		symbol, side, quantity, price, leverage, marginRequired)

	return result, nil
}

// CloseLong 平多仓
func (t *MockTrader) CloseLong(symbol string, quantity float64) (map[string]interface{}, error) {
	return t.closePosition(symbol, "long", quantity)
}

// CloseShort 平空仓
func (t *MockTrader) CloseShort(symbol string, quantity float64) (map[string]interface{}, error) {
	return t.closePosition(symbol, "short", quantity)
}

func (t *MockTrader) closePosition(symbol, side string, quantity float64) (map[string]interface{}, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	key := symbol + "_" + side
	pos, exists := t.positions[key]
	if !exists || pos.Quantity == 0 {
		return nil, fmt.Errorf("没有找到 %s %s 持仓", symbol, side)
	}

	// 如果数量为0，平全部
	if quantity == 0 {
		quantity = pos.Quantity
	}

	if quantity > pos.Quantity {
		quantity = pos.Quantity
	}

	// 获取市场价格
	currentPrice, err := t.GetMarketPrice(symbol)
	if err != nil {
		return nil, err
	}

	// 计算盈亏
	positionValue := pos.Quantity * currentPrice
	marginUsed := positionValue / float64(pos.Leverage)
	
	var pnl float64
	if pos.Side == "long" {
		pnl = (currentPrice - pos.EntryPrice) * pos.Quantity
	} else {
		pnl = (pos.EntryPrice - currentPrice) * pos.Quantity
	}

	// 更新余额
	t.balance += pnl
	t.available += marginUsed

	// 更新持仓
	pos.Quantity -= quantity
	if pos.Quantity <= 0 {
		delete(t.positions, key)
	}
	
	// 保存状态
	if err := t.saveState(); err != nil {
		log.Printf("⚠️ 保存状态失败: %v", err)
	}

	result := make(map[string]interface{})
	result["orderId"] = int(time.Now().Unix())
	result["symbol"] = symbol
	result["status"] = "FILLED"

	log.Printf("✓ Mock平仓成功: %s %s %.4f (盈亏:%.2f, 余额:%.2f)", 
		symbol, side, quantity, pnl, t.balance)

	return result, nil
}

// SetLeverage 设置杠杆（Mock中不实际操作）
func (t *MockTrader) SetLeverage(symbol string, leverage int) error {
	log.Printf("  ✓ Mock设置杠杆: %s %dx", symbol, leverage)
	return nil
}

// GetMarketPrice 获取市场价格（从Binance公开API获取，只读）
func (t *MockTrader) GetMarketPrice(symbol string) (float64, error) {
	// 使用market包获取真实市场价格（只读，不需要API密钥）
	// Binance公开API不需要认证
	data, err := market.Get(symbol)
	if err != nil {
		return 0, fmt.Errorf("获取市场价格失败: %w", err)
	}
	return data.CurrentPrice, nil
}

// SetStopLoss 设置止损单（Mock中记录但不执行）
func (t *MockTrader) SetStopLoss(symbol string, positionSide string, quantity, stopPrice float64) error {
	log.Printf("  ✓ Mock设置止损: %s %s 数量%.4f 价格%.4f", symbol, positionSide, quantity, stopPrice)
	// Mock模式下只记录，不实际执行
	return nil
}

// SetTakeProfit 设置止盈单（Mock中记录但不执行）
func (t *MockTrader) SetTakeProfit(symbol string, positionSide string, quantity, takeProfitPrice float64) error {
	log.Printf("  ✓ Mock设置止盈: %s %s 数量%.4f 价格%.4f", symbol, positionSide, quantity, takeProfitPrice)
	// Mock模式下只记录，不实际执行
	return nil
}

// CancelAllOrders 取消所有挂单（Mock中无挂单）
func (t *MockTrader) CancelAllOrders(symbol string) error {
	log.Printf("  ✓ Mock取消挂单: %s (无挂单)", symbol)
	return nil
}

// FormatQuantity 格式化数量
func (t *MockTrader) FormatQuantity(symbol string, quantity float64) (string, error) {
	return fmt.Sprintf("%.4f", quantity), nil
}

// calculateUnrealizedPnL 计算未实现盈亏
func (t *MockTrader) calculateUnrealizedPnL(pos *MockPosition) float64 {
	if pos.Side == "long" {
		return (pos.MarkPrice - pos.EntryPrice) * pos.Quantity
	} else {
		return (pos.EntryPrice - pos.MarkPrice) * pos.Quantity
	}
}

