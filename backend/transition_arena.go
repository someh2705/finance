package main

import (
	"errors"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

var classifierTransitionPairs = [][2]string{
	{RegimeStrongBull, RegimeBull},
	{RegimeBull, RegimeSideways},
	{RegimeSideways, RegimeBear},
	{RegimeBear, RegimeStrongBear},
	{RegimeStrongBear, RegimeBear},
	{RegimeBear, RegimeSideways},
	{RegimeSideways, RegimeBull},
	{RegimeBull, RegimeStrongBull},
}

func RunTransitionArena(data MarketData, base StrategyConfig, request ArenaRequest) (ArenaResponse, error) {
	if request.Objective == "beat_return_and_drawdown" || request.SearchUniverse == "loaded_etfs_all" || len(request.BenchmarkStrategyIDs) > 0 {
		return runBenchmarkTransitionArena(data, base, request)
	}
	if request.MaxResults <= 0 {
		request.MaxResults = 12
	}
	candidateStrategies := transitionArenaCandidates(base)
	results := make([]ArenaResult, 0, len(candidateStrategies))
	for _, candidate := range candidateStrategies {
		result, err := RunStrategy(data, candidate)
		if err != nil {
			continue
		}
		results = append(results, ArenaResult{
			StrategyID:            candidate.ID,
			StrategyName:          candidate.Name,
			ParameterText:         candidate.Metadata["arenaParameters"],
			LookbackDays:          representativeTransitionDuration(candidate),
			RebalanceStepPct:      candidate.RebalanceStepPct,
			FinalValueUSD:         result.FinalValueUSD,
			FinalValueKRW:         result.FinalValueKRW,
			AfterTaxFinalValueKRW: result.AfterTaxFinalValueKRW,
			TotalReturnPct:        result.TotalReturnPct,
			CAGRPct:               result.CAGRPct,
			MaxDrawdownPct:        result.MaxDrawdownPct,
			AnnualVolPct:          result.AnnualVolPct,
			Sharpe:                result.Sharpe,
			Strategy:              strategyPointer(candidate),
		})
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].AfterTaxFinalValueKRW == results[j].AfterTaxFinalValueKRW {
			return results[i].MaxDrawdownPct > results[j].MaxDrawdownPct
		}
		return results[i].AfterTaxFinalValueKRW > results[j].AfterTaxFinalValueKRW
	})
	for i := range results {
		results[i].Rank = i + 1
	}
	if len(results) > request.MaxResults {
		results = results[:request.MaxResults]
	}
	return ArenaResponse{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Candidates:  len(candidateStrategies),
		Results:     results,
	}, nil
}

type arenaGridProfile struct {
	key             string
	label           string
	exposureSlots   []int
	allocationSlots []int
}

func runBenchmarkTransitionArena(data MarketData, base StrategyConfig, request ArenaRequest) (ArenaResponse, error) {
	if len(request.BenchmarkStrategyIDs) == 0 {
		return ArenaResponse{}, errors.New("benchmarkStrategyIds are required for benchmark arena")
	}
	if request.MaxResults <= 0 {
		request.MaxResults = 12
	}
	maxCandidates := request.MaxCandidates
	if maxCandidates <= 0 {
		maxCandidates = 20000
	}
	if maxCandidates > 75000 {
		maxCandidates = 75000
	}

	benchmarkFinal, benchmarkDrawdown := arenaBenchmarkTargets(data, request.BenchmarkStrategyIDs)
	mustBeatDrawdown := request.MaxDrawdownMustBeat || request.Objective == "beat_return_and_drawdown"
	candidateStrategies := broadClassifierCandidates(data, base, request, maxCandidates)
	results := make([]ArenaResult, 0, min(len(candidateStrategies), request.MaxResults*4))

	for _, candidate := range candidateStrategies {
		result, err := RunStrategy(data, candidate)
		if err != nil {
			continue
		}
		duration := representativeTransitionDuration(candidate)
		finalGap := result.AfterTaxFinalValueKRW - benchmarkFinal
		drawdownGap := result.MaxDrawdownPct - benchmarkDrawdown
		beatsDrawdown := !mustBeatDrawdown || drawdownGap > 0
		beatsBenchmarks := finalGap > 0 && beatsDrawdown
		results = append(results, ArenaResult{
			StrategyID:                candidate.ID,
			StrategyName:              candidate.Name,
			ParameterText:             candidate.Metadata["arenaParameters"],
			LookbackDays:              duration,
			RebalanceStepPct:          candidate.RebalanceStepPct,
			FinalValueUSD:             result.FinalValueUSD,
			FinalValueKRW:             result.FinalValueKRW,
			AfterTaxFinalValueKRW:     result.AfterTaxFinalValueKRW,
			TotalReturnPct:            result.TotalReturnPct,
			CAGRPct:                   result.CAGRPct,
			MaxDrawdownPct:            result.MaxDrawdownPct,
			AnnualVolPct:              result.AnnualVolPct,
			Sharpe:                    result.Sharpe,
			BeatsBenchmarks:           beatsBenchmarks,
			BenchmarkFinalValueGapUSD: round2(finalGap / data.FXUSDKRW[len(data.FXUSDKRW)-1]),
			BenchmarkFinalValueGapKRW: round0(finalGap),
			BenchmarkDrawdownGapPct:   round2(drawdownGap),
			AssetSet:                  strategyAssetTickers(candidate),
			TransitionDurationDays:    duration,
			Strategy:                  strategyPointer(candidate),
		})
	}

	results = rankArenaByMDDLimits(results, request.MDDLimitsPct, request.MaxResults)
	sort.Slice(results, func(i, j int) bool {
		if results[i].MDDLimitPct != results[j].MDDLimitPct {
			return results[i].MDDLimitPct < results[j].MDDLimitPct
		}
		if results[i].BeatsBenchmarks != results[j].BeatsBenchmarks {
			return results[i].BeatsBenchmarks
		}
		if results[i].BenchmarkFinalValueGapKRW == results[j].BenchmarkFinalValueGapKRW {
			return results[i].BenchmarkDrawdownGapPct > results[j].BenchmarkDrawdownGapPct
		}
		return results[i].BenchmarkFinalValueGapKRW > results[j].BenchmarkFinalValueGapKRW
	})
	for i := range results {
		results[i].Rank = i + 1
	}
	if len(results) > request.MaxResults {
		results = results[:request.MaxResults]
	}
	return ArenaResponse{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Candidates:  len(candidateStrategies),
		Results:     results,
	}, nil
}

func rankArenaByMDDLimits(results []ArenaResult, limits []float64, maxResults int) []ArenaResult {
	if len(limits) == 0 {
		limits = []float64{10, 15, 20, 25, 30, 40}
	}
	if maxResults <= 0 {
		maxResults = 12
	}
	perLimit := max(1, maxResults/len(limits))
	ranked := []ArenaResult{}
	for _, limit := range limits {
		bucket := []ArenaResult{}
		for _, row := range results {
			row.MDDLimitPct = limit
			row.PassesMDDLimit = math.Abs(row.MaxDrawdownPct) <= limit
			if row.PassesMDDLimit {
				bucket = append(bucket, row)
			}
		}
		sort.Slice(bucket, func(i, j int) bool {
			if bucket[i].AfterTaxFinalValueKRW == bucket[j].AfterTaxFinalValueKRW {
				return bucket[i].MaxDrawdownPct > bucket[j].MaxDrawdownPct
			}
			return bucket[i].AfterTaxFinalValueKRW > bucket[j].AfterTaxFinalValueKRW
		})
		if len(bucket) > perLimit {
			bucket = bucket[:perLimit]
		}
		ranked = append(ranked, bucket...)
	}
	if len(ranked) == 0 {
		return results
	}
	return ranked
}

func arenaBenchmarkTargets(data MarketData, requestedIDs []string) (float64, float64) {
	benchmarks := benchmarkStrategies(requestedIDs)
	bestFinal := 0.0
	bestDrawdown := -1000000.0
	for i, strategy := range benchmarks {
		result, err := RunStrategy(data, strategy)
		if err != nil {
			continue
		}
		if i == 0 || result.AfterTaxFinalValueKRW > bestFinal {
			bestFinal = result.AfterTaxFinalValueKRW
		}
		if i == 0 || result.MaxDrawdownPct > bestDrawdown {
			bestDrawdown = result.MaxDrawdownPct
		}
	}
	return bestFinal, bestDrawdown
}

func benchmarkStrategies(requestedIDs []string) []StrategyConfig {
	strategies := DefaultStrategies()
	if len(requestedIDs) == 0 {
		out := []StrategyConfig{}
		for _, strategy := range strategies {
			if strategy.Metadata["role"] == "benchmark" {
				out = append(out, strategy)
			}
		}
		if len(out) > 0 {
			return out
		}
		if len(strategies) > 3 {
			return strategies[:3]
		}
		return strategies
	}
	wanted := map[string]bool{}
	for _, id := range requestedIDs {
		wanted[id] = true
	}
	out := []StrategyConfig{}
	for _, strategy := range strategies {
		if wanted[strategy.ID] {
			out = append(out, strategy)
		}
	}
	if len(out) == 0 && len(strategies) > 0 {
		return benchmarkStrategies(nil)
	}
	return out
}

func broadClassifierCandidates(data MarketData, base StrategyConfig, request ArenaRequest, maxCandidates int) []StrategyConfig {
	tickers := arenaAssetUniverse(data, request.AllowedAssetTickers)
	durations := request.TransitionDurations
	if len(durations) == 0 {
		durations = []int{5, 10, 21, 42, 63}
	}
	assetCounts := request.CandidateAssetCounts
	if len(assetCounts) == 0 {
		assetCounts = []int{1, 2, 3, 4}
	}
	allowCash := true
	if request.AllowCash != nil {
		allowCash = *request.AllowCash
	}
	out := []StrategyConfig{}
	for _, size := range assetCounts {
		if size <= 0 || size > 4 || len(out) >= maxCandidates {
			continue
		}
		combinationsUntil(tickers, size, func(combo []string) bool {
			if !validAssetGroupCombo(combo) {
				return true
			}
			profiles := gridProfilesForAssets(len(combo), allowCash)
			for _, profile := range profiles {
				for _, duration := range durations {
					out = append(out, classifierGridCandidate(base, combo, profile, duration))
					if len(out) >= maxCandidates {
						return false
					}
				}
			}
			return true
		})
	}
	return out
}

func arenaAssetUniverse(data MarketData, allowed []string) []string {
	allowedSet := map[string]bool{}
	for _, ticker := range allowed {
		allowedSet[ticker] = true
	}
	type scoredTicker struct {
		ticker string
		score  float64
	}
	scored := []scoredTicker{}
	for ticker, prices := range data.Prices {
		if len(allowedSet) > 0 && !allowedSet[ticker] {
			continue
		}
		if !requiredPortfolioAssetSet[ticker] {
			continue
		}
		if !isInvestableTicker(ticker, prices) {
			continue
		}
		scored = append(scored, scoredTicker{ticker: ticker, score: arenaAssetScore(prices)})
	}
	sort.Slice(scored, func(i, j int) bool {
		if scored[i].score == scored[j].score {
			return scored[i].ticker < scored[j].ticker
		}
		return scored[i].score > scored[j].score
	})
	tickers := make([]string, 0, len(scored))
	for _, item := range scored {
		tickers = append(tickers, item.ticker)
	}
	return tickers
}

func validAssetGroupCombo(tickers []string) bool {
	counts := map[string]int{}
	for _, ticker := range tickers {
		group := assetGroupForTicker(ticker)
		if group == "" || group == "cash" {
			continue
		}
		counts[group]++
		if counts[group] > 1 {
			return false
		}
	}
	return true
}

func isInvestableTicker(ticker string, prices []float64) bool {
	if ticker == "" || ticker == CashTicker || strings.HasPrefix(ticker, "^") || len(prices) < 2 {
		return false
	}
	first := prices[0]
	last := prices[len(prices)-1]
	return first > 0 && last > 0
}

func arenaAssetScore(prices []float64) float64 {
	first := prices[0]
	last := prices[len(prices)-1]
	if first <= 0 {
		return -1000000
	}
	peak := first
	maxDrawdown := 0.0
	for _, price := range prices {
		if price > peak {
			peak = price
		}
		if peak > 0 {
			drawdown := price/peak - 1
			if drawdown < maxDrawdown {
				maxDrawdown = drawdown
			}
		}
	}
	return (last/first - 1) + maxDrawdown*0.35
}

func combinationsUntil(tickers []string, size int, visit func([]string) bool) bool {
	combo := make([]string, 0, size)
	var walk func(start int) bool
	walk = func(start int) bool {
		if len(combo) == size {
			copied := append([]string{}, combo...)
			return visit(copied)
		}
		remaining := size - len(combo)
		for i := start; i <= len(tickers)-remaining; i++ {
			combo = append(combo, tickers[i])
			if !walk(i + 1) {
				return false
			}
			combo = combo[:len(combo)-1]
		}
		return true
	}
	return walk(0)
}

func gridProfilesForAssets(assetCount int, allowCash bool) []arenaGridProfile {
	exposures := []struct {
		key   string
		label string
		slots []int
	}{
		{"aggressive", "상승 집중", []int{10, 10, 9, 7, 5}},
		{"defensive", "현금 방어", []int{9, 7, 5, 2, 0}},
		{"dipbuy", "하락 매수", []int{8, 7, 6, 9, 10}},
		{"balanced", "균형 추적", []int{10, 9, 7, 5, 3}},
		{"range_guard", "횡보 절제", []int{9, 8, 4, 3, 1}},
	}
	if !allowCash {
		exposures = []struct {
			key   string
			label string
			slots []int
		}{
			{"fully_invested", "현금 없음", []int{10, 10, 10, 10, 10}},
		}
	}
	allocations := allocationSlotProfiles(assetCount)
	profiles := []arenaGridProfile{}
	for _, exposure := range exposures {
		for _, allocation := range allocations {
			profiles = append(profiles, arenaGridProfile{
				key:             exposure.key + "_" + allocation.key,
				label:           exposure.label + "/" + allocation.label,
				exposureSlots:   exposure.slots,
				allocationSlots: allocation.slots,
			})
		}
	}
	return profiles
}

func allocationSlotProfiles(assetCount int) []struct {
	key   string
	label string
	slots []int
} {
	switch assetCount {
	case 1:
		return []struct {
			key   string
			label string
			slots []int
		}{{"single", "단일", []int{10}}}
	case 2:
		return []struct {
			key   string
			label string
			slots []int
		}{
			{"equal", "균등", []int{5, 5}},
			{"front", "선두 70", []int{7, 3}},
			{"back", "후미 70", []int{3, 7}},
		}
	case 3:
		return []struct {
			key   string
			label string
			slots []int
		}{
			{"equal", "균등", []int{4, 3, 3}},
			{"front", "선두 60", []int{6, 2, 2}},
			{"back", "후미 60", []int{2, 2, 6}},
			{"barbell", "양끝", []int{5, 1, 4}},
		}
	default:
		return []struct {
			key   string
			label string
			slots []int
		}{
			{"equal", "균등", []int{3, 3, 2, 2}},
			{"front", "선두 50", []int{5, 2, 2, 1}},
			{"back", "후미 50", []int{1, 2, 2, 5}},
			{"barbell", "양끝", []int{4, 1, 1, 4}},
		}
	}
}

func classifierGridCandidate(base StrategyConfig, tickers []string, profile arenaGridProfile, duration int) StrategyConfig {
	targets := gridTargets(tickers, profile)
	candidate := base
	candidate.ID = "arena-grid-" + strings.Join(tickers, "-") + "-" + profile.key + "-" + strconv.Itoa(duration)
	candidate.Name = "탐색 후보 · " + strings.Join(tickers, "/")
	candidate.Description = "로드된 ETF 전체에서 국면별 비중 격자로 생성한 후보입니다."
	candidate.Assets = assetConfigsFromTickers(tickers)
	candidate.Rule = RegimeRule{
		Mode:             RegimeRuleMarketClassifier,
		ReferenceTicker:  "SPY",
		LookbackDays:     20,
		BullThresholdPct: 999,
		BearThresholdPct: -999,
	}
	candidate.PortfolioTargets = cloneTargetMap(targets)
	candidate.TransitionRules = transitionRulesForTargets(targets, duration)
	candidate.RebalanceIntervalDays = 1
	candidate.RebalanceStepPct = 1
	candidate.OnRegimeChangeDuringRebalance = "restart"
	candidate.Metadata = cloneMetadata(base.Metadata)
	candidate.Metadata["role"] = "candidate"
	candidate.Metadata["searchUniverse"] = "loaded_etfs_all"
	candidate.Metadata["arenaParameters"] = profile.label + " · " + strconv.Itoa(duration) + "거래일"
	return candidate
}

func gridTargets(tickers []string, profile arenaGridProfile) map[string]map[string]float64 {
	regimes := []string{RegimeStrongBull, RegimeBull, RegimeSideways, RegimeBear, RegimeStrongBear}
	targets := map[string]map[string]float64{}
	for i, regime := range regimes {
		exposureSlots := profile.exposureSlots[i]
		assetSlots := distributeSlots(exposureSlots, profile.allocationSlots)
		weights := map[string]float64{}
		for j, slots := range assetSlots {
			if slots > 0 {
				weights[tickers[j]] = float64(slots) / 10
			}
		}
		if cashSlots := 10 - exposureSlots; cashSlots > 0 {
			weights[CashTicker] = float64(cashSlots) / 10
		}
		targets[regime] = weights
	}
	return targets
}

func distributeSlots(total int, allocation []int) []int {
	type remainder struct {
		index int
		value int
	}
	slots := make([]int, len(allocation))
	remainders := make([]remainder, 0, len(allocation))
	used := 0
	for i, share := range allocation {
		scaled := total * share
		slots[i] = scaled / 10
		used += slots[i]
		remainders = append(remainders, remainder{index: i, value: scaled % 10})
	}
	sort.Slice(remainders, func(i, j int) bool {
		if remainders[i].value == remainders[j].value {
			return remainders[i].index < remainders[j].index
		}
		return remainders[i].value > remainders[j].value
	})
	for i := 0; i < total-used; i++ {
		slots[remainders[i%len(remainders)].index]++
	}
	return slots
}

func assetConfigsFromTickers(tickers []string) []AssetConfig {
	assets := make([]AssetConfig, 0, len(tickers))
	for _, ticker := range tickers {
		assets = append(assets, AssetConfig{Ticker: ticker, Name: ticker, Kind: arenaAssetKind(ticker)})
	}
	return assets
}

func arenaAssetKind(ticker string) string {
	switch ticker {
	case "TLT", "SGOV":
		return "bond"
	case "JEPI", "JEPQ", "GPIQ":
		return "covered_call"
	case "QLD":
		return "risk_asset"
	default:
		return "index"
	}
}

func strategyAssetTickers(strategy StrategyConfig) []string {
	tickers := make([]string, 0, len(strategy.Assets))
	for _, asset := range strategy.Assets {
		tickers = append(tickers, asset.Ticker)
	}
	return tickers
}

func transitionArenaCandidates(base StrategyConfig) []StrategyConfig {
	candidates := []StrategyConfig{markArenaCandidate(base, "현재 선택 전략")}
	if hasAsset(base, "GPIQ") && hasAsset(base, "SPYG") && hasAsset(base, "QLD") {
		candidates = append(candidates, multiAssetClassifierCandidates(base)...)
		return candidates
	}
	if hasAsset(base, "QLD") {
		candidates = append(candidates, singleAssetClassifierCandidates(base, "QLD")...)
		return candidates
	}
	if hasAsset(base, "QQQ") {
		candidates = append(candidates, singleAssetClassifierCandidates(base, "QQQ")...)
	}
	return candidates
}

func singleAssetClassifierCandidates(base StrategyConfig, ticker string) []StrategyConfig {
	profiles := []struct {
		name    string
		weights map[string]float64
	}{
		{"공격 고정", map[string]float64{RegimeStrongBull: 1.00, RegimeBull: 1.00, RegimeSideways: 1.00, RegimeBear: 1.00, RegimeStrongBear: 1.00}},
		{"상승 집중", map[string]float64{RegimeStrongBull: 1.00, RegimeBull: 0.90, RegimeSideways: 0.55, RegimeBear: 0.25, RegimeStrongBear: 0.00}},
		{"회복 집중", map[string]float64{RegimeStrongBull: 0.95, RegimeBull: 0.90, RegimeSideways: 0.75, RegimeBear: 0.65, RegimeStrongBear: 0.35}},
		{"하락 매수", map[string]float64{RegimeStrongBull: 0.75, RegimeBull: 0.70, RegimeSideways: 0.65, RegimeBear: 0.85, RegimeStrongBear: 1.00}},
		{"횡보 방어", map[string]float64{RegimeStrongBull: 0.90, RegimeBull: 0.75, RegimeSideways: 0.45, RegimeBear: 0.20, RegimeStrongBear: 0.10}},
	}
	durations := []int{5, 10, 21}
	out := []StrategyConfig{}
	for _, profile := range profiles {
		for _, duration := range durations {
			targets := map[string]map[string]float64{}
			for regime, weight := range profile.weights {
				targets[regime] = map[string]float64{ticker: weight, CashTicker: 1 - weight}
			}
			out = append(out, classifierProfileCandidate(base, profile.name, duration, targets))
		}
	}
	return out
}

func multiAssetClassifierCandidates(base StrategyConfig) []StrategyConfig {
	profiles := []struct {
		name    string
		targets map[string]map[string]float64
	}{
		{
			name: "QLD 집중",
			targets: map[string]map[string]float64{
				RegimeStrongBull: {"QLD": 1},
				RegimeBull:       {"QLD": 1},
				RegimeSideways:   {"QLD": 1},
				RegimeBear:       {"QLD": 1},
				RegimeStrongBear: {"QLD": 1},
			},
		},
		{
			name: "성장 가속",
			targets: map[string]map[string]float64{
				RegimeStrongBull: {"SPYG": 0.25, "QLD": 0.75},
				RegimeBull:       {"SPYG": 0.35, "QLD": 0.60, CashTicker: 0.05},
				RegimeSideways:   {"GPIQ": 0.20, "SPYG": 0.30, "QLD": 0.45, CashTicker: 0.05},
				RegimeBear:       {"GPIQ": 0.30, "SPYG": 0.20, "QLD": 0.30, CashTicker: 0.20},
				RegimeStrongBear: {"GPIQ": 0.35, "QLD": 0.15, CashTicker: 0.50},
			},
		},
		{
			name: "반등 추적",
			targets: map[string]map[string]float64{
				RegimeStrongBull: {"GPIQ": 0.10, "SPYG": 0.30, "QLD": 0.60},
				RegimeBull:       {"GPIQ": 0.15, "SPYG": 0.35, "QLD": 0.45, CashTicker: 0.05},
				RegimeSideways:   {"GPIQ": 0.20, "SPYG": 0.25, "QLD": 0.45, CashTicker: 0.10},
				RegimeBear:       {"GPIQ": 0.20, "SPYG": 0.20, "QLD": 0.45, CashTicker: 0.15},
				RegimeStrongBear: {"GPIQ": 0.20, "SPYG": 0.15, "QLD": 0.45, CashTicker: 0.20},
			},
		},
		{
			name: "현금 완충",
			targets: map[string]map[string]float64{
				RegimeStrongBull: {"GPIQ": 0.20, "SPYG": 0.50, "QLD": 0.25, CashTicker: 0.05},
				RegimeBull:       {"GPIQ": 0.25, "SPYG": 0.45, "QLD": 0.20, CashTicker: 0.10},
				RegimeSideways:   {"GPIQ": 0.35, "SPYG": 0.30, "QLD": 0.10, CashTicker: 0.25},
				RegimeBear:       {"GPIQ": 0.35, "SPYG": 0.15, CashTicker: 0.50},
				RegimeStrongBear: {"GPIQ": 0.25, CashTicker: 0.75},
			},
		},
		{
			name: "인컴 균형",
			targets: map[string]map[string]float64{
				RegimeStrongBull: {"GPIQ": 0.25, "SPYG": 0.45, "QLD": 0.25, CashTicker: 0.05},
				RegimeBull:       {"GPIQ": 0.35, "SPYG": 0.40, "QLD": 0.20, CashTicker: 0.05},
				RegimeSideways:   {"GPIQ": 0.45, "SPYG": 0.30, "QLD": 0.10, CashTicker: 0.15},
				RegimeBear:       {"GPIQ": 0.45, "SPYG": 0.20, "QLD": 0.10, CashTicker: 0.25},
				RegimeStrongBear: {"GPIQ": 0.35, "QLD": 0.10, CashTicker: 0.55},
			},
		},
	}
	durations := []int{5, 10, 21}
	out := []StrategyConfig{}
	for _, profile := range profiles {
		for _, duration := range durations {
			out = append(out, classifierProfileCandidate(base, profile.name, duration, profile.targets))
		}
	}
	return out
}

func classifierProfileCandidate(base StrategyConfig, profileName string, duration int, targets map[string]map[string]float64) StrategyConfig {
	candidate := base
	candidate.ID = base.ID + "-arena-" + profileName + "-" + strconv.Itoa(duration)
	candidate.Name = "탐색 후보 · " + profileName
	candidate.PortfolioTargets = cloneTargetMap(targets)
	candidate.TransitionRules = transitionRulesForTargets(targets, duration)
	candidate.RebalanceIntervalDays = 1
	candidate.RebalanceStepPct = 1
	candidate.Metadata = cloneMetadata(base.Metadata)
	candidate.Metadata["arenaParameters"] = profileName + " · " + strconv.Itoa(duration) + "거래일"
	return candidate
}

func transitionRulesForTargets(targets map[string]map[string]float64, duration int) []TransitionRule {
	rules := make([]TransitionRule, 0, len(classifierTransitionPairs))
	for _, pair := range classifierTransitionPairs {
		toTargets := targets[pair[1]]
		if len(toTargets) == 0 {
			toTargets = map[string]float64{CashTicker: 1}
		}
		rules = append(rules, TransitionRule{
			From:         pair[0],
			To:           pair[1],
			Targets:      cloneWeights(toTargets),
			DurationDays: duration,
		})
	}
	return rules
}

func markArenaCandidate(strategy StrategyConfig, text string) StrategyConfig {
	strategy.Metadata = cloneMetadata(strategy.Metadata)
	strategy.Metadata["arenaParameters"] = text
	return strategy
}

func representativeTransitionDuration(strategy StrategyConfig) int {
	if len(strategy.TransitionRules) == 0 {
		return strategy.RebalanceIntervalDays
	}
	return strategy.TransitionRules[0].DurationDays
}

func hasAsset(strategy StrategyConfig, ticker string) bool {
	for _, asset := range strategy.Assets {
		if asset.Ticker == ticker {
			return true
		}
	}
	return false
}

func cloneTargetMap(input map[string]map[string]float64) map[string]map[string]float64 {
	output := map[string]map[string]float64{}
	for regime, weights := range input {
		output[regime] = cloneWeights(weights)
	}
	return output
}

func cloneWeights(input map[string]float64) map[string]float64 {
	output := map[string]float64{}
	for ticker, weight := range input {
		output[ticker] = weight
	}
	return output
}

func cloneMetadata(input map[string]string) map[string]string {
	output := map[string]string{}
	for key, value := range input {
		output[key] = value
	}
	return output
}

func strategyPointer(strategy StrategyConfig) *StrategyConfig {
	copied := strategy
	return &copied
}
