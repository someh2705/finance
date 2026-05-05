package main

import "math"

const classifierEpsilon = 0.0000001

var sectorTickers = []string{"XLY", "XLI", "XLF", "XLE", "XLP", "XLU", "XLV", "XLK", "XLC", "XLB", "XLRE"}
var cyclicalSectorTickers = []string{"XLY", "XLI", "XLF", "XLE"}
var defensiveSectorTickers = []string{"XLP", "XLU", "XLV"}
var breadthProxyTickers = []string{"SPY", "RSP", "QQQ", "IWM", "HYG", "LQD", "XLY", "XLI", "XLF", "XLE", "XLP", "XLU", "XLV", "XLK", "XLC", "XLB", "XLRE"}

type MarketRegimeSnapshot struct {
	Regime string
	Score  int
	Inputs MarketRegimeInputs
}

type MarketRegimeInputs struct {
	SPYRet        float64 `json:"spyRet"`
	SPYIntraday   float64 `json:"spyIntraday"`
	SPYRangePos   float64 `json:"spyRangePos"`
	RSPSpy        float64 `json:"rspSpy"`
	QQQSpy        float64 `json:"qqqSpy"`
	IWMSpy        float64 `json:"iwmSpy"`
	VIXRet        float64 `json:"vixRet"`
	VIXZ          float64 `json:"vixZ"`
	CreditRet     float64 `json:"creditRet"`
	AdvRatio      float64 `json:"advRatio"`
	UpVolRatio    float64 `json:"upVolRatio"`
	RelVol        float64 `json:"relVol"`
	MA20Gap       float64 `json:"ma20Gap"`
	MA20Slope     float64 `json:"ma20Slope"`
	BBPos         float64 `json:"bbPos"`
	SectorUpRatio float64 `json:"sectorUpRatio"`
	CycDef        float64 `json:"cycDef"`
	BreadthSource string  `json:"breadthSource"`
	Adjustment    string  `json:"adjustment"`
	FinalRegime   string  `json:"finalRegime"`
}

type MarketClassifierConfig struct {
	Terms       []ClassifierTerm        `json:"terms"`
	Boundaries  ClassifierBoundaries    `json:"boundaries"`
	Adjustments ClassifierAdjustmentSet `json:"adjustments"`
}

type ClassifierTerm struct {
	Key            string  `json:"key"`
	Label          string  `json:"label,omitempty"`
	Score          string  `json:"score"`
	Weight         int     `json:"weight"`
	Threshold      float64 `json:"threshold,omitempty"`
	UpperThreshold float64 `json:"upperThreshold,omitempty"`
	LowerThreshold float64 `json:"lowerThreshold,omitempty"`
	Disabled       bool    `json:"disabled,omitempty"`
}

type ClassifierBoundaries struct {
	StrongBullMin   int `json:"strongBullMin"`
	BullMin         int `json:"bullMin"`
	BearBelow       int `json:"bearBelow"`
	StrongBearBelow int `json:"strongBearBelow"`
}

type ClassifierAdjustmentSet struct {
	MixedBox          ClassifierAdjustment `json:"mixedBox"`
	WeakParticipation ClassifierAdjustment `json:"weakParticipation"`
	RiskOffMinimum    ClassifierAdjustment `json:"riskOffMinimum"`
	RiskOnMinimum     ClassifierAdjustment `json:"riskOnMinimum"`
}

type ClassifierAdjustment struct {
	Disabled   bool               `json:"disabled,omitempty"`
	Thresholds map[string]float64 `json:"thresholds,omitempty"`
}

func ClassifyMarketRegime(data MarketData, index int) MarketRegimeSnapshot {
	return ClassifyMarketRegimeWithConfig(data, index, nil)
}

func ClassifyMarketRegimeWithConfig(data MarketData, index int, config *MarketClassifierConfig) MarketRegimeSnapshot {
	if index <= 0 || index >= len(data.Dates) {
		return MarketRegimeSnapshot{Regime: RegimeSideways}
	}

	spyRet := dayReturn(data, "SPY", index)
	rspRet := dayReturn(data, "RSP", index)
	qqqRet := dayReturn(data, "QQQ", index)
	iwmRet := dayReturn(data, "IWM", index)
	hygRet := dayReturn(data, "HYG", index)
	lqdRet := dayReturn(data, "LQD", index)

	spyOHLCV := data.OHLCV["SPY"]
	spyCurrent := priceAt(data, "SPY", index)
	spyOpen := ohlcvAt(spyOHLCV.Open, index, spyCurrent)
	spyHigh := ohlcvAt(spyOHLCV.High, index, spyCurrent)
	spyLow := ohlcvAt(spyOHLCV.Low, index, spyCurrent)
	spyVolume := ohlcvAt(spyOHLCV.Volume, index, 0)
	spyIntraday := safeRatio(spyCurrent, spyOpen) - 1
	spyRangePos := (spyCurrent - spyLow) / math.Max(spyHigh-spyLow, classifierEpsilon)

	rspSpy := rspRet - spyRet
	qqqSpy := qqqRet - spyRet
	iwmSpy := iwmRet - spyRet

	vix := vixSeries(data)
	vixCurrent := seriesAt(vix, index)
	vixPrev := seriesAt(vix, index-1)
	vixRet := safeRatio(vixCurrent, vixPrev) - 1
	vixMean, vixStd := historicalMeanStd(vix, index, 252)
	vixZ := 0.0
	if vixStd > 0 {
		vixZ = (vixCurrent - vixMean) / math.Max(vixStd, classifierEpsilon)
	}

	creditRet := hygRet - lqdRet
	advRatio, upVolRatio, breadthSource := marketBreadth(data, index)
	relVol := spyVolume / math.Max(historicalVolumeAverage(data, "SPY", index, 20), classifierEpsilon)
	ma20 := movingAverageAt(data.Prices["SPY"], index, 20)
	ma20Ago := movingAverageAt(data.Prices["SPY"], index-5, 20)
	ma20Gap := safeRatio(spyCurrent, ma20) - 1
	ma20Slope := safeRatio(ma20, ma20Ago) - 1
	bbLower, bbUpper := bollingerAt(data.Prices["SPY"], index, 20, 2)
	bbPos := (spyCurrent - bbLower) / math.Max(bbUpper-bbLower, classifierEpsilon)
	sectorUpRatio := sectorUpRatio(data, index)
	cycDef := averageSectorReturn(data, cyclicalSectorTickers, index) - averageSectorReturn(data, defensiveSectorTickers, index)

	inputs := MarketRegimeInputs{
		SPYRet:        round4(spyRet),
		SPYIntraday:   round4(spyIntraday),
		SPYRangePos:   round4(spyRangePos),
		RSPSpy:        round4(rspSpy),
		QQQSpy:        round4(qqqSpy),
		IWMSpy:        round4(iwmSpy),
		VIXRet:        round4(vixRet),
		VIXZ:          round4(vixZ),
		CreditRet:     round4(creditRet),
		AdvRatio:      round4(advRatio),
		UpVolRatio:    round4(upVolRatio),
		RelVol:        round4(relVol),
		MA20Gap:       round4(ma20Gap),
		MA20Slope:     round4(ma20Slope),
		BBPos:         round4(bbPos),
		SectorUpRatio: round4(sectorUpRatio),
		CycDef:        round4(cycDef),
		BreadthSource: breadthSource,
	}
	effectiveConfig := effectiveClassifierConfig(config)
	values := map[string]float64{
		"spyRet": spyRet, "spyIntraday": spyIntraday, "spyRangePos": spyRangePos,
		"rspSpy": rspSpy, "qqqSpy": qqqSpy, "iwmSpy": iwmSpy,
		"vixRet": vixRet, "vixZ": vixZ, "creditRet": creditRet,
		"advRatio": advRatio, "upVolRatio": upVolRatio, "relVol": relVol,
		"ma20Gap": ma20Gap, "ma20Slope": ma20Slope, "bbPos": bbPos,
		"sectorUpRatio": sectorUpRatio, "cycDef": cycDef,
	}
	scoreInputs := MarketRegimeInputs{SPYRet: spyRet, RelVol: relVol}
	score := classifierScore(values, scoreInputs, effectiveConfig.Terms)
	regime := scoreToRegimeWithBoundaries(score, effectiveConfig.Boundaries)
	adjustment := "none"
	if adjustmentEnabled(effectiveConfig.Adjustments.MixedBox) &&
		math.Abs(spyRet) < adjustmentThreshold(effectiveConfig.Adjustments.MixedBox, "spyAbsRetMax", 0.003) &&
		bbPos >= adjustmentThreshold(effectiveConfig.Adjustments.MixedBox, "bbMin", 0.45) &&
		bbPos <= adjustmentThreshold(effectiveConfig.Adjustments.MixedBox, "bbMax", 0.55) &&
		advRatio >= adjustmentThreshold(effectiveConfig.Adjustments.MixedBox, "advMin", 0.47) &&
		advRatio <= adjustmentThreshold(effectiveConfig.Adjustments.MixedBox, "advMax", 0.53) &&
		upVolRatio >= adjustmentThreshold(effectiveConfig.Adjustments.MixedBox, "upVolMin", 0.45) &&
		upVolRatio <= adjustmentThreshold(effectiveConfig.Adjustments.MixedBox, "upVolMax", 0.55) {
		regime = RegimeSideways
		adjustment = "mixed_box"
	}
	if adjustmentEnabled(effectiveConfig.Adjustments.WeakParticipation) &&
		spyRet > adjustmentThreshold(effectiveConfig.Adjustments.WeakParticipation, "spyRetMin", 0) &&
		rspSpy < adjustmentThreshold(effectiveConfig.Adjustments.WeakParticipation, "rspSpyMax", -0.002) &&
		advRatio < adjustmentThreshold(effectiveConfig.Adjustments.WeakParticipation, "advMax", 0.50) {
		regime = weakenOneLevel(regime)
		adjustment = "weak_participation"
	}
	if adjustmentEnabled(effectiveConfig.Adjustments.RiskOffMinimum) &&
		spyRet < adjustmentThreshold(effectiveConfig.Adjustments.RiskOffMinimum, "spyRetMax", 0) &&
		vixRet > adjustmentThreshold(effectiveConfig.Adjustments.RiskOffMinimum, "vixRetMin", 0.06) &&
		creditRet < adjustmentThreshold(effectiveConfig.Adjustments.RiskOffMinimum, "creditMax", -0.002) &&
		spyRangePos < adjustmentThreshold(effectiveConfig.Adjustments.RiskOffMinimum, "rangeMax", 0.25) {
		regime = atMostBearishMinimum(regime)
		adjustment = "risk_off_minimum"
	}
	if adjustmentEnabled(effectiveConfig.Adjustments.RiskOnMinimum) &&
		spyRet > adjustmentThreshold(effectiveConfig.Adjustments.RiskOnMinimum, "spyRetMin", 0) &&
		vixRet < adjustmentThreshold(effectiveConfig.Adjustments.RiskOnMinimum, "vixRetMax", -0.04) &&
		creditRet > adjustmentThreshold(effectiveConfig.Adjustments.RiskOnMinimum, "creditMin", 0.0015) &&
		advRatio > adjustmentThreshold(effectiveConfig.Adjustments.RiskOnMinimum, "advMin", 0.60) &&
		upVolRatio > adjustmentThreshold(effectiveConfig.Adjustments.RiskOnMinimum, "upVolMin", 0.60) {
		regime = atLeastBullishMinimum(regime)
		adjustment = "risk_on_minimum"
	}
	inputs.Adjustment = adjustment
	inputs.FinalRegime = regime
	return MarketRegimeSnapshot{
		Regime: regime,
		Score:  score,
		Inputs: inputs,
	}
}

func scoreToRegime(score int) string {
	return scoreToRegimeWithBoundaries(score, defaultClassifierBoundaries())
}

func scoreToRegimeWithBoundaries(score int, boundaries ClassifierBoundaries) string {
	switch {
	case score >= boundaries.StrongBullMin:
		return RegimeStrongBull
	case score >= boundaries.BullMin:
		return RegimeBull
	case score > boundaries.BearBelow:
		return RegimeSideways
	case score > boundaries.StrongBearBelow:
		return RegimeBear
	default:
		return RegimeStrongBear
	}
}

func effectiveClassifierConfig(config *MarketClassifierConfig) MarketClassifierConfig {
	defaultConfig := DefaultMarketClassifierConfig()
	if config == nil {
		return defaultConfig
	}
	out := *config
	if len(out.Terms) == 0 {
		out.Terms = defaultConfig.Terms
	}
	if out.Boundaries.StrongBullMin == 0 && out.Boundaries.BullMin == 0 && out.Boundaries.BearBelow == 0 && out.Boundaries.StrongBearBelow == 0 {
		out.Boundaries = defaultConfig.Boundaries
	}
	out.Adjustments = mergeAdjustmentSet(out.Adjustments, defaultConfig.Adjustments)
	return out
}

func DefaultMarketClassifierConfig() MarketClassifierConfig {
	return MarketClassifierConfig{
		Terms: []ClassifierTerm{
			{Key: "spyRet", Label: "SPY 수익률", Score: "direction", Weight: 4, Threshold: 0.006},
			{Key: "spyIntraday", Label: "SPY 당일 구조", Score: "direction", Weight: 2, Threshold: 0.003},
			{Key: "spyRangePos", Label: "SPY 고저 위치", Score: "position", Weight: 2, UpperThreshold: 0.70, LowerThreshold: 0.30},
			{Key: "rspSpy", Label: "RSP 상대강도", Score: "direction", Weight: 2, Threshold: 0.002},
			{Key: "qqqSpy", Label: "QQQ 상대강도", Score: "direction", Weight: 1, Threshold: 0.002},
			{Key: "iwmSpy", Label: "IWM 상대강도", Score: "direction", Weight: 1, Threshold: 0.002},
			{Key: "vixRet", Label: "VIX 변화", Score: "direction", Weight: -4, Threshold: 0.04},
			{Key: "vixZ", Label: "VIX z-score", Score: "direction", Weight: -2, Threshold: 0.50},
			{Key: "creditRet", Label: "크레딧 위험선호", Score: "direction", Weight: 3, Threshold: 0.0015},
			{Key: "advRatio", Label: "상승 종목 비율", Score: "position", Weight: 3, UpperThreshold: 0.58, LowerThreshold: 0.42},
			{Key: "upVolRatio", Label: "상승 거래대금 비율", Score: "position", Weight: 2, UpperThreshold: 0.60, LowerThreshold: 0.40},
			{Key: "relVol", Label: "거래량 확인", Score: "volume_confirm", Weight: 1},
			{Key: "ma20Gap", Label: "20일선 괴리", Score: "direction", Weight: 2, Threshold: 0.003},
			{Key: "ma20Slope", Label: "20일선 기울기", Score: "direction", Weight: 1, Threshold: 0.002},
			{Key: "bbPos", Label: "볼린저밴드 위치", Score: "position", Weight: 1, UpperThreshold: 0.60, LowerThreshold: 0.40},
			{Key: "sectorUpRatio", Label: "섹터 참여도", Score: "position", Weight: 2, UpperThreshold: 0.70, LowerThreshold: 0.30},
			{Key: "cycDef", Label: "경기민감-방어", Score: "direction", Weight: 1, Threshold: 0.002},
		},
		Boundaries: defaultClassifierBoundaries(),
		Adjustments: ClassifierAdjustmentSet{
			MixedBox: ClassifierAdjustment{Thresholds: map[string]float64{
				"spyAbsRetMax": 0.003, "bbMin": 0.45, "bbMax": 0.55, "advMin": 0.47, "advMax": 0.53, "upVolMin": 0.45, "upVolMax": 0.55,
			}},
			WeakParticipation: ClassifierAdjustment{Thresholds: map[string]float64{
				"spyRetMin": 0, "rspSpyMax": -0.002, "advMax": 0.50,
			}},
			RiskOffMinimum: ClassifierAdjustment{Thresholds: map[string]float64{
				"spyRetMax": 0, "vixRetMin": 0.06, "creditMax": -0.002, "rangeMax": 0.25,
			}},
			RiskOnMinimum: ClassifierAdjustment{Thresholds: map[string]float64{
				"spyRetMin": 0, "vixRetMax": -0.04, "creditMin": 0.0015, "advMin": 0.60, "upVolMin": 0.60,
			}},
		},
	}
}

func defaultClassifierBoundaries() ClassifierBoundaries {
	return ClassifierBoundaries{StrongBullMin: 14, BullMin: 7, BearBelow: -7, StrongBearBelow: -14}
}

func mergeAdjustmentSet(input ClassifierAdjustmentSet, fallback ClassifierAdjustmentSet) ClassifierAdjustmentSet {
	return ClassifierAdjustmentSet{
		MixedBox:          mergeAdjustment(input.MixedBox, fallback.MixedBox),
		WeakParticipation: mergeAdjustment(input.WeakParticipation, fallback.WeakParticipation),
		RiskOffMinimum:    mergeAdjustment(input.RiskOffMinimum, fallback.RiskOffMinimum),
		RiskOnMinimum:     mergeAdjustment(input.RiskOnMinimum, fallback.RiskOnMinimum),
	}
}

func mergeAdjustment(input ClassifierAdjustment, fallback ClassifierAdjustment) ClassifierAdjustment {
	if input.Thresholds == nil {
		input.Thresholds = fallback.Thresholds
	}
	return input
}

func classifierScore(values map[string]float64, inputs MarketRegimeInputs, terms []ClassifierTerm) int {
	score := 0
	for _, term := range terms {
		if term.Disabled {
			continue
		}
		termScore := 0
		switch term.Score {
		case "position":
			termScore = positionScore(values[term.Key], term.UpperThreshold, term.LowerThreshold)
		case "volume_confirm":
			termScore = volumeConfirmScore(inputs.RelVol, inputs.SPYRet)
		default:
			termScore = directionScore(values[term.Key], term.Threshold)
		}
		score += term.Weight * termScore
	}
	return score
}

func adjustmentEnabled(adjustment ClassifierAdjustment) bool {
	return !adjustment.Disabled
}

func adjustmentThreshold(adjustment ClassifierAdjustment, key string, fallback float64) float64 {
	if adjustment.Thresholds == nil {
		return fallback
	}
	value, ok := adjustment.Thresholds[key]
	if !ok {
		return fallback
	}
	return value
}

func weakenOneLevel(regime string) string {
	switch regime {
	case RegimeStrongBull:
		return RegimeBull
	case RegimeBull:
		return RegimeSideways
	case RegimeSideways:
		return RegimeBear
	default:
		return RegimeStrongBear
	}
}

func atMostBearishMinimum(regime string) string {
	if regime == RegimeStrongBear {
		return RegimeStrongBear
	}
	return RegimeBear
}

func atLeastBullishMinimum(regime string) string {
	if regime == RegimeStrongBull {
		return RegimeStrongBull
	}
	return RegimeBull
}

func directionScore(value float64, threshold float64) int {
	if value >= threshold {
		return 1
	}
	if value <= -threshold {
		return -1
	}
	return 0
}

func positionScore(value float64, upperThreshold float64, lowerThreshold float64) int {
	if value >= upperThreshold {
		return 1
	}
	if value <= lowerThreshold {
		return -1
	}
	return 0
}

func volumeConfirmScore(relVol float64, spyRet float64) int {
	if relVol >= 1.15 && spyRet > 0 {
		return 1
	}
	if relVol >= 1.15 && spyRet < 0 {
		return -1
	}
	return 0
}

func dayReturn(data MarketData, ticker string, index int) float64 {
	series := data.Prices[ticker]
	if index <= 0 || index >= len(series) || series[index-1] <= 0 {
		return 0
	}
	return series[index]/series[index-1] - 1
}

func marketBreadth(data MarketData, index int) (float64, float64, string) {
	if validBreadthAt(data.Breadth, index) {
		advancers := data.Breadth.Advancers[index]
		decliners := data.Breadth.Decliners[index]
		upVolume := data.Breadth.UpVolume[index]
		downVolume := data.Breadth.DownVolume[index]
		source := data.Breadth.Source
		if source == "" {
			source = "data.breadth"
		}
		return advancers / math.Max(advancers+decliners, 1),
			upVolume / math.Max(upVolume+downVolume, 1),
			source
	}
	advRatio, upVolRatio := derivedBreadth(data, index)
	return advRatio, upVolRatio, "derived_from_loaded_etfs"
}

func validBreadthAt(breadth BreadthSeries, index int) bool {
	return index >= 0 &&
		index < len(breadth.Advancers) &&
		index < len(breadth.Decliners) &&
		index < len(breadth.UpVolume) &&
		index < len(breadth.DownVolume)
}

func derivedBreadth(data MarketData, index int) (float64, float64) {
	advancers := 0.0
	decliners := 0.0
	upVolume := 0.0
	downVolume := 0.0
	for _, ticker := range breadthProxyTickers {
		ret := dayReturn(data, ticker, index)
		volume := ohlcvAt(data.OHLCV[ticker].Volume, index, 0) * priceAt(data, ticker, index)
		switch {
		case ret > 0:
			advancers++
			upVolume += volume
		case ret < 0:
			decliners++
			downVolume += volume
		}
	}
	advRatio := advancers / math.Max(advancers+decliners, 1)
	upVolRatio := upVolume / math.Max(upVolume+downVolume, 1)
	return advRatio, upVolRatio
}

func sectorUpRatio(data MarketData, index int) float64 {
	up := 0.0
	for _, ticker := range sectorTickers {
		if dayReturn(data, ticker, index) > 0 {
			up++
		}
	}
	return up / 11
}

func averageSectorReturn(data MarketData, tickers []string, index int) float64 {
	if len(tickers) == 0 {
		return 0
	}
	sum := 0.0
	for _, ticker := range tickers {
		sum += dayReturn(data, ticker, index)
	}
	return sum / float64(len(tickers))
}

func vixSeries(data MarketData) []float64 {
	if series := data.Context["^VIX"]; len(series) > 0 {
		return series
	}
	if series := data.Context["VIX"]; len(series) > 0 {
		return series
	}
	return data.Prices["VIX"]
}

func historicalMeanStd(series []float64, index int, lookback int) (float64, float64) {
	if index <= 1 || len(series) == 0 {
		return 0, 0
	}
	start := max(0, index-lookback)
	window := series[start:index]
	if len(window) < 20 {
		return 0, 0
	}
	avg := mean(window)
	variance := 0.0
	for _, value := range window {
		diff := value - avg
		variance += diff * diff
	}
	return avg, math.Sqrt(variance / float64(len(window)))
}

func historicalVolumeAverage(data MarketData, ticker string, index int, lookback int) float64 {
	volume := data.OHLCV[ticker].Volume
	if index <= 0 || len(volume) == 0 {
		return 0
	}
	start := max(0, index-lookback)
	return mean(volume[start:index])
}

func movingAverageAt(series []float64, index int, lookback int) float64 {
	if index < 0 || index >= len(series) {
		return 0
	}
	start := index - lookback + 1
	if start < 0 {
		return 0
	}
	return mean(series[start : index+1])
}

func bollingerAt(series []float64, index int, lookback int, sigma float64) (float64, float64) {
	ma := movingAverageAt(series, index, lookback)
	if ma <= 0 {
		return 0, 0
	}
	window := series[index-lookback+1 : index+1]
	variance := 0.0
	for _, value := range window {
		diff := value - ma
		variance += diff * diff
	}
	stdev := math.Sqrt(variance / float64(len(window)))
	return ma - sigma*stdev, ma + sigma*stdev
}

func safeRatio(numerator float64, denominator float64) float64 {
	if denominator <= 0 {
		return 1
	}
	return numerator / denominator
}

func seriesAt(series []float64, index int) float64 {
	if index < 0 || index >= len(series) {
		return 0
	}
	return series[index]
}

func ohlcvAt(series []float64, index int, fallback float64) float64 {
	if index < 0 || index >= len(series) || series[index] <= 0 {
		return fallback
	}
	return series[index]
}
