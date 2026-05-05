package main

import "testing"

func TestDetectRegimeUsesOnlyHistoricalWindow(t *testing.T) {
	data := GenerateDemoMarketData()
	rule := RegimeRule{
		Mode:             "ma_deviation",
		ReferenceTicker:  "SPY",
		LookbackDays:     20,
		BullThresholdPct: 2,
		BearThresholdPct: -2,
	}
	index := 70
	before := DetectRegime(data, rule, index)
	for i := index + 1; i < len(data.Prices["SPY"]); i++ {
		data.Prices["SPY"][i] *= 100
	}
	after := DetectRegime(data, rule, index)
	if before != after {
		t.Fatalf("future data changed regime: before=%s after=%s", before, after)
	}
}

func TestRunStrategyAppliesCashflowsAndDividends(t *testing.T) {
	data := GenerateDemoMarketData()
	strategy := DefaultStrategies()[1]
	result, err := RunStrategy(data, strategy)
	if err != nil {
		t.Fatal(err)
	}
	if result.ContributionsUSD <= 0 {
		t.Fatalf("expected KRW cashflows converted to USD, got %.2f", result.ContributionsUSD)
	}
	if result.ContributionsKRW <= 0 || result.FinalValueKRW <= 0 {
		t.Fatalf("expected KRW contributions and final value, got contributions=%.2f final=%.2f", result.ContributionsKRW, result.FinalValueKRW)
	}
	if result.DividendsUSD <= 0 {
		t.Fatalf("expected net dividends to enter USD cash, got %.2f", result.DividendsUSD)
	}
	if result.FeesUSD <= 0 || result.TaxesKRW <= 0 {
		t.Fatalf("expected trading fees and simplified taxes, fees=%.2f taxes=%.2f", result.FeesUSD, result.TaxesKRW)
	}
	if _, ok := result.Allocation[CashTicker]; !ok {
		t.Fatalf("expected cash allocation in result")
	}
	if result.AnnualVolPct <= 0 {
		t.Fatalf("expected annualized volatility, got %.2f", result.AnnualVolPct)
	}
}

func TestRunArenaRanksCandidates(t *testing.T) {
	data := GenerateDemoMarketData()
	base := DefaultStrategies()[0]
	base.Rule.Mode = "ma_deviation"
	base.Rule.ReferenceTicker = "QQQ"
	base.PortfolioTargets = map[string]map[string]float64{
		RegimeBull:     {"QQQ": 1},
		RegimeSideways: {"QQQ": 0.6, CashTicker: 0.4},
		RegimeBear:     {CashTicker: 1},
	}
	response, err := RunArena(data, ArenaRequest{
		BaseStrategy:   &base,
		BearThresholds: []float64{-6, -5},
		BullThresholds: []float64{2},
		Lookbacks:      []int{20, 40},
		RebalanceSteps: []float64{1},
		MaxResults:     4,
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.Candidates != 4 {
		t.Fatalf("expected 4 candidates, got %d", response.Candidates)
	}
	if len(response.Results) != 4 {
		t.Fatalf("expected 4 ranked results, got %d", len(response.Results))
	}
	for i := 1; i < len(response.Results); i++ {
		if response.Results[i-1].AfterTaxFinalValueKRW < response.Results[i].AfterTaxFinalValueKRW {
			t.Fatalf("arena results are not sorted by final value")
		}
	}
}

func TestCompositeRegimeConditionsUseAndOr(t *testing.T) {
	data := GenerateDemoMarketData()
	rule := RegimeRule{
		LookbackDays: 20,
		BullOperator: "and",
		BullConditions: []SignalCondition{
			{Indicator: "lookback_return", Ticker: "QQQ", Comparator: "gt", LookbackDays: 20, Threshold: -100},
			{Indicator: "context_level", Ticker: "^VIX", Source: "context", Comparator: "lt", LookbackDays: 2, Threshold: 100},
		},
		BearOperator: "or",
		BearConditions: []SignalCondition{
			{Indicator: "drawdown", Ticker: "QQQ", Comparator: "lt", LookbackDays: 20, Threshold: -999},
			{Indicator: "rsi", Ticker: "QQQ", Comparator: "lt", LookbackDays: 14, Threshold: -1},
		},
	}
	regime := DetectRegime(data, rule, 80)
	if regime != RegimeBull {
		t.Fatalf("expected composite bull condition, got %s", regime)
	}
}

func TestMarketClassifierUsesOnlyKnownData(t *testing.T) {
	data := GenerateDemoMarketData()
	rule := RegimeRule{Mode: RegimeRuleMarketClassifier, ReferenceTicker: "SPY", LookbackDays: 20}
	index := 320
	before := DetectRegime(data, rule, index)
	scoreBefore := ClassifyMarketRegime(data, index).Score
	for ticker, series := range data.Prices {
		for i := index + 1; i < len(series); i++ {
			data.Prices[ticker][i] *= 10
		}
		if ohlcv, ok := data.OHLCV[ticker]; ok {
			for i := index + 1; i < len(ohlcv.Close); i++ {
				ohlcv.Open[i] *= 10
				ohlcv.High[i] *= 10
				ohlcv.Low[i] *= 10
				ohlcv.Close[i] *= 10
				ohlcv.AdjClose[i] *= 10
				ohlcv.Volume[i] *= 10
			}
			data.OHLCV[ticker] = ohlcv
		}
	}
	for ticker, series := range data.Context {
		for i := index + 1; i < len(series); i++ {
			data.Context[ticker][i] *= 10
		}
	}
	after := DetectRegime(data, rule, index)
	scoreAfter := ClassifyMarketRegime(data, index).Score
	if before != after || scoreBefore != scoreAfter {
		t.Fatalf("future data changed classifier: %s/%d -> %s/%d", before, scoreBefore, after, scoreAfter)
	}
}

func TestMarketClassifierUsesBreadthInput(t *testing.T) {
	data := GenerateDemoMarketData()
	index := 320
	data.Breadth = BreadthSeries{
		Advancers:  make([]float64, len(data.Dates)),
		Decliners:  make([]float64, len(data.Dates)),
		UpVolume:   make([]float64, len(data.Dates)),
		DownVolume: make([]float64, len(data.Dates)),
		Source:     "test_breadth",
	}
	data.Breadth.Advancers[index] = 9
	data.Breadth.Decliners[index] = 1
	data.Breadth.UpVolume[index] = 800
	data.Breadth.DownVolume[index] = 200
	snapshot := ClassifyMarketRegime(data, index)
	if snapshot.Inputs.BreadthSource != "test_breadth" {
		t.Fatalf("expected classifier to use breadth series, got %s", snapshot.Inputs.BreadthSource)
	}
	if snapshot.Inputs.AdvRatio != 0.9 || snapshot.Inputs.UpVolRatio != 0.8 {
		t.Fatalf("unexpected breadth ratios: adv=%.2f upvol=%.2f", snapshot.Inputs.AdvRatio, snapshot.Inputs.UpVolRatio)
	}
	if snapshot.Inputs.Adjustment == "" || snapshot.Inputs.FinalRegime == "" {
		t.Fatalf("expected classifier to expose adjustment and final regime")
	}
}

func TestTransitionStrategyRunsFiveRegimePlan(t *testing.T) {
	data := GenerateDemoMarketData()
	strategy := DefaultStrategies()[1]
	result, err := RunStrategy(data, strategy)
	if err != nil {
		t.Fatal(err)
	}
	if len(strategy.TransitionRules) != 8 {
		t.Fatalf("expected user transition rules, got %d", len(strategy.TransitionRules))
	}
	if _, ok := result.RegimeDays[RegimeStrongBull]; !ok {
		t.Fatalf("expected strong bull regime bucket")
	}
	if result.Trades == 0 {
		t.Fatalf("expected transition strategy to trade")
	}
}

func TestBenchmarkStrategiesMatchUserPlan(t *testing.T) {
	strategies := DefaultStrategies()
	expectedIDs := []string{"qqq-no-rebalance", "cash-qqq-market-regime", "gpiq-spyg-qld-market-regime"}
	for i, id := range expectedIDs {
		if strategies[i].ID != id {
			t.Fatalf("benchmark %d expected %s, got %s", i, id, strategies[i].ID)
		}
		if strategies[i].Metadata["role"] != "benchmark" {
			t.Fatalf("expected %s to be marked benchmark", strategies[i].ID)
		}
		if strategies[i].Cashflow.MonthlySalaryKRW != 3000000 || strategies[i].Cashflow.SalaryDepositDay != 20 {
			t.Fatalf("unexpected cashflow for %s: %+v", strategies[i].ID, strategies[i].Cashflow)
		}
		if strategies[i].InitialKRW != 30000000 || strategies[i].InitialUSD != 0 {
			t.Fatalf("expected KRW initial cash for %s, got initialKrw=%.0f initialUsd=%.0f", strategies[i].ID, strategies[i].InitialKRW, strategies[i].InitialUSD)
		}
		if len(strategies[i].Cashflow.Bonuses) != 0 {
			t.Fatalf("expected benchmark %s to use recurring bonus instead of one-off rows", strategies[i].ID)
		}
		if !hasRecurringBonus(strategies[i].Cashflow.RecurringBonuses, 12, 20, 12000000) {
			t.Fatalf("expected recurring Dec 20 bonus for %s", strategies[i].ID)
		}
	}
	if strategies[0].PortfolioTargets[RegimeBull]["QQQ"] != 1 ||
		strategies[0].PortfolioTargets[RegimeSideways]["QQQ"] != 1 ||
		strategies[0].PortfolioTargets[RegimeBear]["QQQ"] != 1 {
		t.Fatalf("expected no-rebalance QQQ benchmark to stay 100%% QQQ")
	}
	if len(strategies[1].TransitionRules) != 8 || strategies[1].TransitionRules[0].DurationDays != 10 {
		t.Fatalf("unexpected cash+QQQ transition rules")
	}
	if strategies[1].TransitionRules[1].Targets["QQQ"] != 0.5 || strategies[1].TransitionRules[1].DurationDays != 21 {
		t.Fatalf("expected bull->sideways QQQ 0.5 for one month")
	}
	if len(strategies[2].TransitionRules) != 8 || strategies[2].TransitionRules[0].Targets["GPIQ"] != 0.3 {
		t.Fatalf("unexpected GPIQ/SPYG/QLD transition rules")
	}
}

func TestSeriesIncludesClassifierRegimeInputsForChart(t *testing.T) {
	data := GenerateDemoMarketData()
	strategy := DefaultStrategies()[0]
	result, err := RunStrategy(data, strategy)
	if err != nil {
		t.Fatal(err)
	}
	latest := result.Series[len(result.Series)-1]
	if latest.RegimeInputs == nil || latest.RegimeInputs.FinalRegime == "" {
		t.Fatalf("expected series points to include classifier regime inputs for chart background")
	}
}

func TestBenchmarkTransitionArenaComparesAgainstBenchmarks(t *testing.T) {
	data := GenerateDemoMarketData()
	base := DefaultStrategies()[0]
	response, err := RunArena(data, ArenaRequest{
		BaseStrategy:         &base,
		Objective:            "beat_return_and_drawdown",
		SearchUniverse:       "loaded_etfs_all",
		BenchmarkStrategyIDs: []string{"qqq-no-rebalance", "cash-qqq-market-regime", "gpiq-spyg-qld-market-regime"},
		MaxDrawdownMustBeat:  true,
		MaxCandidates:        25,
		MaxResults:           5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.Candidates != 25 {
		t.Fatalf("expected 25 generated candidates, got %d", response.Candidates)
	}
	if len(response.Results) == 0 {
		t.Fatalf("expected arena results")
	}
	for _, row := range response.Results {
		expected := row.BenchmarkFinalValueGapUSD > 0 && row.BenchmarkDrawdownGapPct > 0
		if row.BeatsBenchmarks != expected {
			t.Fatalf("beatsBenchmarks mismatch for %s", row.StrategyID)
		}
		if len(row.AssetSet) == 0 || row.TransitionDurationDays == 0 {
			t.Fatalf("expected asset set and transition duration for %s", row.StrategyID)
		}
	}
}

func TestRecurringAndOneTimeBonusesBothApply(t *testing.T) {
	data, err := FilterMarketData(GenerateDemoMarketData(), "2020-01-01", "2022-12-31")
	if err != nil {
		t.Fatal(err)
	}
	strategy := DefaultStrategies()[0]
	strategy.InitialUSD = 0
	strategy.InitialKRW = 0
	strategy.Cashflow = CashflowConfig{
		RecurringBonuses: []RecurringBonusCashflow{
			{ID: "annual-test", Month: 12, Day: 1, AmountKRW: 12000000, StartYear: 2020, EndYear: 2022, Description: "annual"},
		},
		Bonuses: []BonusCashflow{
			{Date: "2021-12-01", AmountKRW: 6000000, Description: "one-time"},
		},
	}
	result, err := RunStrategy(data, strategy)
	if err != nil {
		t.Fatal(err)
	}
	expected := 0.0
	for i, date := range data.Dates {
		if date == "2020-12-01" || date == "2021-12-01" || date == "2022-12-01" {
			expected += 12000000 / data.FXUSDKRW[i]
		}
		if date == "2021-12-01" {
			expected += 6000000 / data.FXUSDKRW[i]
		}
	}
	if diff := result.ContributionsUSD - expected; diff < -0.01 || diff > 0.01 {
		t.Fatalf("unexpected contribution from bonuses: got %.2f expected %.2f", result.ContributionsUSD, expected)
	}
}

func TestClassifierConfigDefaultsAndOverrides(t *testing.T) {
	data := GenerateDemoMarketData()
	index := 320
	defaultConfig := DefaultMarketClassifierConfig()
	base := ClassifyMarketRegimeWithConfig(data, index, nil)
	explicit := ClassifyMarketRegimeWithConfig(data, index, &defaultConfig)
	if base.Score != explicit.Score || base.Regime != explicit.Regime {
		t.Fatalf("nil classifier config differs from default config: %+v vs %+v", base, explicit)
	}

	for i := 30; i < len(data.Dates); i++ {
		base = ClassifyMarketRegimeWithConfig(data, i, nil)
		if base.Score != 0 && base.Regime != RegimeStrongBear {
			index = i
			break
		}
	}
	custom := MarketClassifierConfig{
		Terms: []ClassifierTerm{{Key: "spyRet", Score: "direction", Weight: 0, Threshold: 999}},
		Boundaries: ClassifierBoundaries{
			StrongBullMin:   1000,
			BullMin:         999,
			BearBelow:       100,
			StrongBearBelow: 99,
		},
	}
	base = ClassifyMarketRegimeWithConfig(data, index, nil)
	changed := ClassifyMarketRegimeWithConfig(data, index, &custom)
	if changed.Score != 0 || changed.Regime != RegimeStrongBear {
		t.Fatalf("expected custom classifier to force zero-score strong bear, got score=%d regime=%s", changed.Score, changed.Regime)
	}
	if base.Score == changed.Score || base.Regime == changed.Regime {
		t.Fatalf("expected custom classifier to change score and regime: base=%d/%s custom=%d/%s", base.Score, base.Regime, changed.Score, changed.Regime)
	}
}

func TestBenchmarkArenaRequiresBenchmarkIDs(t *testing.T) {
	data := GenerateDemoMarketData()
	base := DefaultStrategies()[0]
	_, err := RunArena(data, ArenaRequest{
		BaseStrategy: &base,
		Objective:    "beat_return_and_drawdown",
		MaxResults:   1,
	})
	if err == nil {
		t.Fatalf("expected benchmark arena to require benchmark IDs")
	}
}

func TestArenaExtendedFieldsConstrainCandidates(t *testing.T) {
	data := GenerateDemoMarketData()
	base := DefaultStrategies()[0]
	allowCash := false
	response, err := RunArena(data, ArenaRequest{
		BaseStrategy:         &base,
		Objective:            "beat_return_and_drawdown",
		SearchUniverse:       "loaded_etfs_all",
		BenchmarkStrategyIDs: []string{"qqq-no-rebalance", "cash-qqq-market-regime", "gpiq-spyg-qld-market-regime"},
		AllowedAssetTickers:  []string{"QLD", "SGOV"},
		CandidateAssetCounts: []int{2},
		TransitionDurations:  []int{5},
		AllowCash:            &allowCash,
		MaxDrawdownMustBeat:  true,
		MaxCandidates:        10,
		MaxResults:           3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.Candidates != 3 {
		t.Fatalf("expected exactly 3 constrained candidates, got %d", response.Candidates)
	}
	if len(response.Results) == 0 {
		t.Fatalf("expected constrained arena results")
	}
	for _, row := range response.Results {
		if row.TransitionDurationDays != 5 {
			t.Fatalf("expected transition duration 5, got %d", row.TransitionDurationDays)
		}
		if len(row.AssetSet) != 2 || !containsAll(row.AssetSet, []string{"QLD", "SGOV"}) {
			t.Fatalf("expected QLD+SGOV asset set, got %#v", row.AssetSet)
		}
		for regime, targets := range row.Strategy.PortfolioTargets {
			if _, ok := targets[CashTicker]; ok {
				t.Fatalf("did not expect cash target in %s when allowCash=false: %#v", regime, targets)
			}
		}
	}
}

func TestSeedPeriodsAssetUniverseAndOrderSheet(t *testing.T) {
	data := GenerateDemoMarketData()
	summary := summarizeMarketData(data)
	if summary.Start > "2017-01-20" || summary.End < "2025-01-20" {
		t.Fatalf("demo data does not cover required political periods: %s - %s", summary.Start, summary.End)
	}
	if len(summary.Periods) != 3 {
		t.Fatalf("expected three required backtest periods, got %d", len(summary.Periods))
	}
	for _, ticker := range RequiredPortfolioAssets {
		if len(data.Prices[ticker]) != len(data.Dates) {
			t.Fatalf("required portfolio asset %s missing proxy history", ticker)
		}
	}
	for _, strategy := range DefaultStrategies() {
		if err := validateAssetGroupSelections(strategy.Assets); err != nil {
			t.Fatalf("default strategy violates one-ETF-per-group rule: %s: %v", strategy.ID, err)
		}
	}

	strategy := DefaultStrategies()[2]
	sheet, err := BuildOrderSheet(data, OrderSheetRequest{
		Strategy: &strategy,
		Portfolio: PortfolioStateInput{
			CashUSD:          1500,
			YTDRealizedPLKRW: 120000,
			YTDDividendsKRW:  80000,
			YTDFeesKRW:       20000,
			Holdings: []PortfolioHoldingInput{
				{Ticker: "QQQ", Quantity: 30, AverageCostUSD: 250},
				{Ticker: "GPIQ", Quantity: 10, AverageCostUSD: 40},
			},
		},
		RebalanceDays: 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if sheet.Regime == "" || sheet.DecisionDate == "" || sheet.ExecutionDate == "" {
		t.Fatalf("expected today's regime and dates in order sheet: %+v", sheet)
	}
	if sheet.TaxInputs.YTDRealizedPLKRW != 120000 || sheet.RebalanceDays != 5 {
		t.Fatalf("expected order sheet to echo tax inputs and rebalance days")
	}
	foundSell := false
	for _, order := range sheet.Orders {
		if order.Action == "sell" && order.Ticker == "QQQ" && order.FeeKRW > 0 {
			foundSell = true
		}
	}
	if !foundSell {
		t.Fatalf("expected order sheet to sell an existing non-target holding with fees, orders=%#v", sheet.Orders)
	}
}

func hasRecurringBonus(bonuses []RecurringBonusCashflow, month int, day int, amount float64) bool {
	for _, bonus := range bonuses {
		if bonus.Month == month && bonus.Day == day && bonus.AmountKRW == amount {
			return true
		}
	}
	return false
}

func containsAll(values []string, expected []string) bool {
	set := map[string]bool{}
	for _, value := range values {
		set[value] = true
	}
	for _, value := range expected {
		if !set[value] {
			return false
		}
	}
	return true
}

func TestFilterMarketDataByDateRange(t *testing.T) {
	data := GenerateDemoMarketData()
	filtered, err := FilterMarketData(data, "2021-01-01", "2021-12-31")
	if err != nil {
		t.Fatal(err)
	}
	if filtered.Dates[0] < "2021-01-01" || filtered.Dates[len(filtered.Dates)-1] > "2021-12-31" {
		t.Fatalf("date range not applied: %s - %s", filtered.Dates[0], filtered.Dates[len(filtered.Dates)-1])
	}
	if len(filtered.Prices["QQQ"]) != len(filtered.Dates) || len(filtered.Context["^VIX"]) != len(filtered.Dates) {
		t.Fatalf("series were not sliced with dates")
	}
}

func TestMarketSummaryReportsExpandedCoverage(t *testing.T) {
	data := GenerateDemoMarketData()
	summary := summarizeMarketData(data)
	if summary.Coverage.OHLCVSeries != len(data.Prices) {
		t.Fatalf("expected ohlcv coverage for all assets")
	}
	if summary.Coverage.ContextSeries == 0 {
		t.Fatalf("expected market context series")
	}
	if !summary.Coverage.HasFX {
		t.Fatalf("expected aligned FX coverage")
	}
}
