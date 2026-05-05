package main

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"
)

func LoadMarketData() (MarketData, error) {
	candidates := []string{}
	if envPath := os.Getenv("MARKET_DATA_PATH"); envPath != "" {
		candidates = append(candidates, envPath)
	}
	candidates = append(candidates,
		filepath.Join("data", "market_data.json"),
		filepath.Join("..", "data", "market_data.json"),
	)
	for _, path := range candidates {
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var data MarketData
		if err := json.Unmarshal(content, &data); err != nil {
			return MarketData{}, err
		}
		if data.Source == "" {
			data.Source = path
		}
		return ensureSeedMarketData(data), nil
	}
	return GenerateDemoMarketData(), nil
}

func ensureSeedMarketData(data MarketData) MarketData {
	if !coversRequiredSeedPeriod(data) || !hasRequiredPortfolioAssets(data) {
		demo := GenerateDemoMarketData()
		demo.Source = "deterministic demo/proxy data for required 2017-2025 KRW ETF backtests"
		return demo
	}
	return data
}

func coversRequiredSeedPeriod(data MarketData) bool {
	if len(data.Dates) == 0 {
		return false
	}
	return data.Dates[0] <= "2017-01-20" && data.Dates[len(data.Dates)-1] >= "2025-01-20"
}

func hasRequiredPortfolioAssets(data MarketData) bool {
	for _, ticker := range RequiredPortfolioAssets {
		if len(data.Prices[ticker]) != len(data.Dates) {
			return false
		}
	}
	return true
}

func FilterMarketData(data MarketData, startText, endText string) (MarketData, error) {
	if startText == "" && endText == "" {
		return data, nil
	}
	if len(data.Dates) == 0 {
		return data, nil
	}
	startIndex := 0
	endIndex := len(data.Dates)
	for i, date := range data.Dates {
		if startText != "" && date < startText {
			startIndex = i + 1
		}
		if endText != "" && date > endText {
			endIndex = i
			break
		}
	}
	if startIndex >= endIndex {
		return MarketData{}, errors.New("selected date range has no market data")
	}
	filtered := data
	filtered.Dates = append([]string{}, data.Dates[startIndex:endIndex]...)
	filtered.FXUSDKRW = sliceFloat(data.FXUSDKRW, startIndex, endIndex)
	filtered.Prices = sliceFloatMap(data.Prices, startIndex, endIndex)
	filtered.Dividends = sliceFloatMap(data.Dividends, startIndex, endIndex)
	filtered.Splits = sliceFloatMap(data.Splits, startIndex, endIndex)
	filtered.Context = sliceFloatMap(data.Context, startIndex, endIndex)
	filtered.Breadth = sliceBreadth(data.Breadth, startIndex, endIndex)
	filtered.OHLCV = map[string]OHLCVSeries{}
	for ticker, series := range data.OHLCV {
		filtered.OHLCV[ticker] = OHLCVSeries{
			Open:     sliceFloat(series.Open, startIndex, endIndex),
			High:     sliceFloat(series.High, startIndex, endIndex),
			Low:      sliceFloat(series.Low, startIndex, endIndex),
			Close:    sliceFloat(series.Close, startIndex, endIndex),
			AdjClose: sliceFloat(series.AdjClose, startIndex, endIndex),
			Volume:   sliceFloat(series.Volume, startIndex, endIndex),
		}
	}
	return filtered, nil
}

func sliceBreadth(input BreadthSeries, start, end int) BreadthSeries {
	return BreadthSeries{
		Advancers:  sliceFloat(input.Advancers, start, end),
		Decliners:  sliceFloat(input.Decliners, start, end),
		UpVolume:   sliceFloat(input.UpVolume, start, end),
		DownVolume: sliceFloat(input.DownVolume, start, end),
		Source:     input.Source,
	}
}

func sliceFloatMap(input map[string][]float64, start, end int) map[string][]float64 {
	output := map[string][]float64{}
	for key, values := range input {
		output[key] = sliceFloat(values, start, end)
	}
	return output
}

func sliceFloat(values []float64, start, end int) []float64 {
	if len(values) == 0 {
		return []float64{}
	}
	return append([]float64{}, values[start:end]...)
}

func GenerateDemoMarketData() MarketData {
	start := time.Date(2017, 1, 20, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 5, 4, 0, 0, 0, 0, time.UTC)
	tickers := []string{"SPY", "RSP", "QQQ", "IWM", "HYG", "LQD", "GPIQ", "JEPQ", "SPYG", "QLD", "TLT", "SGOV", "XLY", "XLI", "XLF", "XLE", "XLP", "XLU", "XLV", "XLK", "XLC", "XLB", "XLRE"}
	prices := map[string][]float64{}
	ohlcv := map[string]OHLCVSeries{}
	dividends := map[string][]float64{}
	splits := map[string][]float64{}
	context := map[string][]float64{
		"^GSPC": {},
		"^VIX":  {},
		"^TNX":  {},
		"^IRX":  {},
	}
	contextNames := map[string]string{
		"^GSPC": "S&P 500 지수",
		"^VIX":  "CBOE 변동성 지수",
		"^TNX":  "미국 10년물 금리",
		"^IRX":  "미국 13주 국채 금리",
	}
	last := map[string]float64{
		"SPY":  245,
		"RSP":  88,
		"QQQ":  150,
		"IWM":  145,
		"HYG":  82,
		"LQD":  112,
		"GPIQ": 48,
		"SPYG": 33,
		"QLD":  36,
		"JEPQ": 50,
		"TLT":  118,
		"SGOV": 100,
		"XLY":  98,
		"XLI":  64,
		"XLK":  61,
		"XLF":  22,
		"XLE":  54,
		"XLP":  50,
		"XLV":  88,
		"XLU":  48,
		"XLC":  42,
		"XLB":  46,
		"XLRE": 35,
	}
	for _, ticker := range tickers {
		prices[ticker] = []float64{}
		ohlcv[ticker] = OHLCVSeries{}
		dividends[ticker] = []float64{}
		splits[ticker] = []float64{}
	}
	dates := []string{}
	fx := []float64{}

	tradingIndex := 0
	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		if day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
			continue
		}
		dates = append(dates, day.Format("2006-01-02"))
		phase := (tradingIndex / 170) % 6
		pressure := marketPressure(phase)
		fx = append(fx, 1180+95*math.Sin(float64(tradingIndex)/135)+35*math.Cos(float64(tradingIndex)/49)-pressure*28)
		context["^GSPC"] = append(context["^GSPC"], round2(3200+float64(tradingIndex)*2.1+pressure*240+120*math.Sin(float64(tradingIndex)/55)))
		context["^VIX"] = append(context["^VIX"], round2(18-pressure*5+7*math.Abs(math.Sin(float64(tradingIndex)/32))))
		context["^TNX"] = append(context["^TNX"], round2(2.1+0.9*math.Sin(float64(tradingIndex)/160)-pressure*0.25))
		context["^IRX"] = append(context["^IRX"], round2(1.2+0.65*math.Sin(float64(tradingIndex)/180)))
		for _, ticker := range tickers {
			drift, amplitude := assetDrift(ticker, pressure)
			wave := math.Sin(float64(tradingIndex)/11+float64(len(ticker))) * amplitude
			shock := math.Cos(float64(tradingIndex)/37+float64(day.Month())) * amplitude * 0.6
			open := last[ticker] * (1 + wave*0.25)
			last[ticker] = math.Max(4, last[ticker]*(1+drift+wave+shock))
			close := round2(last[ticker])
			high := round2(math.Max(open, last[ticker]) * (1 + amplitude*3.5))
			low := round2(math.Min(open, last[ticker]) * (1 - amplitude*3.2))
			volume := round2((1_100_000 + 180_000*float64(len(ticker))) * (1 + math.Abs(shock)*80))
			prices[ticker] = append(prices[ticker], close)
			series := ohlcv[ticker]
			series.Open = append(series.Open, round2(open))
			series.High = append(series.High, high)
			series.Low = append(series.Low, low)
			series.Close = append(series.Close, close)
			series.AdjClose = append(series.AdjClose, close)
			series.Volume = append(series.Volume, volume)
			ohlcv[ticker] = series
			dividends[ticker] = append(dividends[ticker], demoDividend(ticker, day))
			splits[ticker] = append(splits[ticker], 0)
		}
		tradingIndex++
	}

	data := MarketData{
		SchemaVersion: "2.0",
		Dates:         dates,
		Prices:        prices,
		OHLCV:         ohlcv,
		Dividends:     dividends,
		Splits:        splits,
		Context:       context,
		ContextNames:  contextNames,
		FXUSDKRW:      fx,
		Source:        "deterministic demo data; run scripts/fetch_market_data.py for yfinance data",
	}
	data.Breadth = buildDerivedBreadth(data)
	return data
}

func DefaultStrategies() []StrategyConfig {
	cashflow := benchmarkCashflow()
	return []StrategyConfig{
		qqqNoRebalanceStrategy(cashflow),
		cashQQQRegimeStrategy(cashflow),
		gpiqSPYGQLDRegimeStrategy(cashflow),
		jepqSPYGSGOVRegimeStrategy(cashflow),
	}
}

func benchmarkCashflow() CashflowConfig {
	return CashflowConfig{
		MonthlySalaryKRW: DefaultMonthlySalaryKRW,
		SalaryDepositDay: DefaultSalaryDepositDay,
		RecurringBonuses: []RecurringBonusCashflow{
			{ID: "annual-dec-bonus", Month: DefaultAnnualBonusMonth, Day: DefaultAnnualBonusDay, AmountKRW: DefaultAnnualBonusKRW, StartYear: 2017, EndYear: 2035, Description: "annual performance bonus"},
		},
	}
}

func qqqNoRebalanceStrategy(cashflow CashflowConfig) StrategyConfig {
	return StrategyConfig{
		ID:          "qqq-no-rebalance",
		Name:        "QQQ 100% 무리밸런싱",
		Description: "초기 3천만원, 매월 20일 300만원, 매년 12월 20일 1200만원을 QQQ에 투자합니다.",
		Assets: []AssetConfig{
			{Ticker: "QQQ", Name: "나스닥 100 ETF", Kind: "index"},
		},
		Rule: RegimeRule{
			Mode:             RegimeRuleBuyHold,
			ReferenceTicker:  "QQQ",
			LookbackDays:     60,
			BullThresholdPct: 999,
			BearThresholdPct: -999,
		},
		PortfolioTargets: map[string]map[string]float64{
			RegimeBull:     {"QQQ": 1},
			RegimeSideways: {"QQQ": 1},
			RegimeBear:     {"QQQ": 1},
		},
		RebalanceIntervalDays:         1,
		RebalanceStepPct:              1,
		OnRegimeChangeDuringRebalance: "restart",
		DividendTaxRate:               DefaultDividendWithholdingRate,
		Cashflow:                      cashflow,
		InitialKRW:                    DefaultInitialKRW,
		InitialUSD:                    0,
		TaxModel:                      defaultTaxModel(),
		TradingCost:                   defaultTradingCost(),
		Metadata:                      map[string]string{"role": "benchmark", "generatedPreset": "true", "assetGroups": "index:QQQ"},
	}
}

func cashQQQRegimeStrategy(cashflow CashflowConfig) StrategyConfig {
	return StrategyConfig{
		ID:          "cash-qqq-market-regime",
		Name:        "현금+QQQ 국면 전환",
		Description: "자동 생성 국면 공식으로 QQQ와 달러 현금 비중을 이동합니다.",
		Assets: []AssetConfig{
			{Ticker: "QQQ", Name: "나스닥 100 ETF", Kind: "index"},
		},
		Rule: RegimeRule{
			Mode:             RegimeRuleMarketClassifier,
			ReferenceTicker:  "SPY",
			LookbackDays:     20,
			BullThresholdPct: 999,
			BearThresholdPct: -999,
		},
		PortfolioTargets: map[string]map[string]float64{
			RegimeStrongBull: {"QQQ": 0.9, CashTicker: 0.1},
			RegimeBull:       {"QQQ": 0.8, CashTicker: 0.2},
			RegimeSideways:   {"QQQ": 0.6, CashTicker: 0.4},
			RegimeBear:       {"QQQ": 0.8, CashTicker: 0.2},
			RegimeStrongBear: {"QQQ": 0.9, CashTicker: 0.1},
		},
		TransitionRules: []TransitionRule{
			{From: RegimeStrongBull, To: RegimeBull, Targets: map[string]float64{"QQQ": 0.7, CashTicker: 0.3}, DurationDays: 10},
			{From: RegimeBull, To: RegimeSideways, Targets: map[string]float64{"QQQ": 0.5, CashTicker: 0.5}, DurationDays: 21},
			{From: RegimeSideways, To: RegimeBear, Targets: map[string]float64{"QQQ": 0.7, CashTicker: 0.3}, DurationDays: 21},
			{From: RegimeBear, To: RegimeStrongBear, Targets: map[string]float64{"QQQ": 0.9, CashTicker: 0.1}, DurationDays: 10},
			{From: RegimeStrongBear, To: RegimeBear, Targets: map[string]float64{"QQQ": 0.9, CashTicker: 0.1}, DurationDays: 10},
			{From: RegimeBear, To: RegimeSideways, Targets: map[string]float64{"QQQ": 0.9, CashTicker: 0.1}, DurationDays: 21},
			{From: RegimeSideways, To: RegimeBull, Targets: map[string]float64{"QQQ": 0.9, CashTicker: 0.1}, DurationDays: 21},
			{From: RegimeBull, To: RegimeStrongBull, Targets: map[string]float64{"QQQ": 0.9, CashTicker: 0.1}, DurationDays: 10},
		},
		RebalanceIntervalDays:         1,
		RebalanceStepPct:              1,
		OnRegimeChangeDuringRebalance: "restart",
		DividendTaxRate:               DefaultDividendWithholdingRate,
		Cashflow:                      cashflow,
		InitialKRW:                    DefaultInitialKRW,
		InitialUSD:                    0,
		TaxModel:                      defaultTaxModel(),
		TradingCost:                   defaultTradingCost(),
		Metadata:                      map[string]string{"role": "benchmark", "classifier": "market_regime_v1", "generatedPreset": "true", "assetGroups": "index:QQQ,cash:USD"},
	}
}

func gpiqSPYGQLDRegimeStrategy(cashflow CashflowConfig) StrategyConfig {
	return StrategyConfig{
		ID:          "gpiq-spyg-qld-market-regime",
		Name:        "GPIQ+SPYG+QLD 국면 전환",
		Description: "인컴, 성장, 레버리지 위험자산을 한 종목씩 고정해 자동 탐색 기준으로 운용합니다.",
		Assets: []AssetConfig{
			{Ticker: "GPIQ", Name: "나스닥 커버드콜 인컴 ETF", Kind: "covered_call"},
			{Ticker: "SPYG", Name: "S&P 500 성장주 ETF", Kind: "index"},
			{Ticker: "QLD", Name: "나스닥 100 2배 ETF", Kind: "risk_asset"},
		},
		Rule: RegimeRule{
			Mode:             RegimeRuleMarketClassifier,
			ReferenceTicker:  "SPY",
			LookbackDays:     20,
			BullThresholdPct: 999,
			BearThresholdPct: -999,
		},
		PortfolioTargets: map[string]map[string]float64{
			RegimeStrongBull: {"GPIQ": 0.3, "SPYG": 0.5, "QLD": 0.2},
			RegimeBull:       {"GPIQ": 0.25, "SPYG": 0.4, "QLD": 0.25, CashTicker: 0.1},
			RegimeSideways:   {"GPIQ": 0.35, "SPYG": 0.35, "QLD": 0.2, CashTicker: 0.1},
			RegimeBear:       {"GPIQ": 0.2, "SPYG": 0.2, "QLD": 0.4, CashTicker: 0.2},
			RegimeStrongBear: {"GPIQ": 0.3, "SPYG": 0.3, "QLD": 0.4},
		},
		TransitionRules: []TransitionRule{
			{From: RegimeStrongBull, To: RegimeBull, Targets: map[string]float64{"GPIQ": 0.3, "SPYG": 0.5, "QLD": 0.1, CashTicker: 0.1}, DurationDays: 21},
			{From: RegimeBull, To: RegimeSideways, Targets: map[string]float64{"GPIQ": 0.5, "SPYG": 0.5}, DurationDays: 10},
			{From: RegimeSideways, To: RegimeBear, Targets: map[string]float64{"GPIQ": 0.4, "SPYG": 0.4, "QLD": 0.2}, DurationDays: 10},
			{From: RegimeBear, To: RegimeStrongBear, Targets: map[string]float64{"GPIQ": 0.3, "SPYG": 0.3, "QLD": 0.4}, DurationDays: 10},
			{From: RegimeStrongBear, To: RegimeBear, Targets: map[string]float64{"GPIQ": 0.2, "SPYG": 0.2, "QLD": 0.4, CashTicker: 0.2}, DurationDays: 10},
			{From: RegimeBear, To: RegimeSideways, Targets: map[string]float64{"GPIQ": 0.2, "SPYG": 0.2, "QLD": 0.4, CashTicker: 0.2}, DurationDays: 21},
			{From: RegimeSideways, To: RegimeBull, Targets: map[string]float64{"GPIQ": 0.2, "SPYG": 0.3, "QLD": 0.4, CashTicker: 0.1}, DurationDays: 21},
			{From: RegimeBull, To: RegimeStrongBull, Targets: map[string]float64{"GPIQ": 0.3, "SPYG": 0.5, "QLD": 0.2}, DurationDays: 21},
		},
		RebalanceIntervalDays:         1,
		RebalanceStepPct:              1,
		OnRegimeChangeDuringRebalance: "restart",
		DividendTaxRate:               DefaultDividendWithholdingRate,
		Cashflow:                      cashflow,
		InitialKRW:                    DefaultInitialKRW,
		InitialUSD:                    0,
		TaxModel:                      defaultTaxModel(),
		TradingCost:                   defaultTradingCost(),
		Metadata:                      map[string]string{"role": "benchmark", "classifier": "market_regime_v1", "generatedPreset": "true", "assetGroups": "covered_call:GPIQ,index:SPYG,risk_asset:QLD"},
	}
}

func jepqSPYGSGOVRegimeStrategy(cashflow CashflowConfig) StrategyConfig {
	strategy := gpiqSPYGQLDRegimeStrategy(cashflow)
	strategy.ID = "jepq-spyg-sgov-market-regime"
	strategy.Name = "JEPQ+SPYG+SGOV 방어 전환"
	strategy.Description = "커버드콜, 성장주, 초단기채를 한 종목씩 고정한 낮은 MDD 후보입니다."
	strategy.Assets = []AssetConfig{
		{Ticker: "JEPQ", Name: "나스닥 커버드콜 ETF", Kind: "covered_call"},
		{Ticker: "SPYG", Name: "S&P 500 성장주 ETF", Kind: "index"},
		{Ticker: "SGOV", Name: "초단기 미국채 ETF", Kind: "bond"},
	}
	strategy.PortfolioTargets = map[string]map[string]float64{
		RegimeStrongBull: {"SPYG": 0.55, "JEPQ": 0.25, "SGOV": 0.10, CashTicker: 0.10},
		RegimeBull:       {"SPYG": 0.45, "JEPQ": 0.30, "SGOV": 0.15, CashTicker: 0.10},
		RegimeSideways:   {"SPYG": 0.25, "JEPQ": 0.40, "SGOV": 0.25, CashTicker: 0.10},
		RegimeBear:       {"SPYG": 0.10, "JEPQ": 0.25, "SGOV": 0.45, CashTicker: 0.20},
		RegimeStrongBear: {"JEPQ": 0.15, "SGOV": 0.60, CashTicker: 0.25},
	}
	strategy.TransitionRules = transitionRulesForTargets(strategy.PortfolioTargets, 21)
	strategy.Metadata = map[string]string{"classifier": "market_regime_v1", "generatedPreset": "true", "assetGroups": "covered_call:JEPQ,index:SPYG,bond:SGOV"}
	return strategy
}

func defaultTaxModel() TaxModelConfig {
	return TaxModelConfig{
		DividendWithholdingRate:          DefaultDividendWithholdingRate,
		CapitalGainsTaxRate:              DefaultForeignStockCapitalGainsTaxRate,
		CapitalGainsDeductionKRW:         DefaultForeignStockCapitalGainsDeductionKRW,
		FinancialIncomeThresholdKRW:      DefaultFinancialIncomeThresholdKRW,
		ComprehensiveIncomeSurtaxEnabled: true,
	}
}

func defaultTradingCost() TradingCostConfig {
	return TradingCostConfig{FeeRate: TossTradingFeeRate}
}

func marketPressure(phase int) float64 {
	switch phase {
	case 0, 3:
		return 1.0
	case 1:
		return 0.15
	case 2, 5:
		return -0.95
	default:
		return 0.35
	}
}

func assetDrift(ticker string, pressure float64) (float64, float64) {
	switch ticker {
	case "QLD":
		return 0.00048 + pressure*0.0011, 0.0047
	case "QQQ":
		return 0.00035 + pressure*0.00055, 0.0023
	case "SPYG", "XLK", "XLC", "XLY":
		return 0.00032 + pressure*0.00048, 0.0020
	case "SPY":
		return 0.00028 + pressure*0.00038, 0.0017
	case "RSP", "IWM", "XLI", "XLF", "XLB":
		return 0.00024 + pressure*0.00036, 0.0018
	case "SCHD":
		return 0.00020 + pressure*0.00024, 0.0011
	case "GPIQ", "JEPQ":
		return 0.00013 + pressure*0.00013, 0.0008
	case "TLT", "LQD":
		return 0.00010 - pressure*0.00018, 0.0015
	case "SGOV":
		return 0.00007, 0.00008
	case "HYG":
		return 0.00018 + pressure*0.00022, 0.0012
	case "XLP", "XLU", "XLV":
		return 0.00016 + pressure*0.00014, 0.0010
	case "XLE":
		return 0.00020 + pressure*0.00020 + 0.00005*math.Sin(pressure), 0.0022
	default:
		return 0.0002, 0.001
	}
}

func demoDividend(ticker string, day time.Time) float64 {
	switch ticker {
	case "GPIQ":
		if day.Day() >= 8 && day.Day() <= 10 {
			return 0.28
		}
	case "JEPQ":
		if day.Day() >= 8 && day.Day() <= 10 {
			return 0.42
		}
	case "SPY", "SPYG":
		if (day.Month() == time.March || day.Month() == time.June || day.Month() == time.September || day.Month() == time.December) && day.Day() >= 15 && day.Day() <= 17 {
			return 1.45
		}
	case "QQQ":
		if (day.Month() == time.March || day.Month() == time.June || day.Month() == time.September || day.Month() == time.December) && day.Day() >= 25 && day.Day() <= 27 {
			return 0.62
		}
	case "TLT":
		if day.Day() >= 1 && day.Day() <= 3 {
			return 0.24
		}
	case "SGOV":
		if day.Day() >= 1 && day.Day() <= 3 {
			return 0.36
		}
	}
	return 0
}

func buildDerivedBreadth(data MarketData) BreadthSeries {
	breadth := BreadthSeries{
		Advancers:  make([]float64, len(data.Dates)),
		Decliners:  make([]float64, len(data.Dates)),
		UpVolume:   make([]float64, len(data.Dates)),
		DownVolume: make([]float64, len(data.Dates)),
		Source:     "derived_from_required_etfs",
	}
	for i := range data.Dates {
		for _, ticker := range breadthProxyTickers {
			if i <= 0 || i >= len(data.Prices[ticker]) {
				continue
			}
			ret := dayReturn(data, ticker, i)
			volume := ohlcvAt(data.OHLCV[ticker].Volume, i, 0) * priceAt(data, ticker, i)
			switch {
			case ret > 0:
				breadth.Advancers[i]++
				breadth.UpVolume[i] += volume
			case ret < 0:
				breadth.Decliners[i]++
				breadth.DownVolume[i] += volume
			}
		}
	}
	return breadth
}

func sortedKeys[T any](input map[string]T) []string {
	keys := make([]string, 0, len(input))
	for key := range input {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
