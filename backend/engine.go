package main

import (
	"errors"
	"math"
	"runtime"
	"sort"
	"sync"
	"time"
)

const CashTicker = "USD_CASH"

const (
	DefaultInitialKRW                           = 30_000_000
	DefaultMonthlySalaryKRW                     = 3_000_000
	DefaultAnnualBonusKRW                       = 12_000_000
	DefaultSalaryDepositDay                     = 20
	DefaultAnnualBonusMonth                     = 12
	DefaultAnnualBonusDay                       = 20
	TossTradingFeeRate                          = 0.001
	DefaultDividendWithholdingRate              = 0.15
	DefaultForeignStockCapitalGainsTaxRate      = 0.22
	DefaultForeignStockCapitalGainsDeductionKRW = 2_500_000
	DefaultFinancialIncomeThresholdKRW          = 20_000_000
)

var RequiredPortfolioAssets = []string{"QQQ", "SPYG", "QLD", "GPIQ", "JEPQ", "TLT", "SGOV"}

var requiredPortfolioAssetSet = map[string]bool{
	"QQQ":  true,
	"SPYG": true,
	"QLD":  true,
	"GPIQ": true,
	"JEPQ": true,
	"TLT":  true,
	"SGOV": true,
}

var assetGroups = map[string][]string{
	"index":        {"QQQ", "SPYG"},
	"covered_call": {"GPIQ", "JEPQ"},
	"bond":         {"TLT", "SGOV"},
	"risk_asset":   {"QLD"},
	"cash":         {CashTicker},
}

const (
	RegimeStrongBull = "strong_bull"
	RegimeBull       = "bull"
	RegimeSideways   = "sideways"
	RegimeBear       = "bear"
	RegimeStrongBear = "strong_bear"

	RegimeRuleMarketClassifier = "market_regime_classifier"
	RegimeRuleBuyHold          = "buy_hold"
)

type MarketData struct {
	SchemaVersion string                 `json:"schemaVersion,omitempty"`
	Dates         []string               `json:"dates"`
	Prices        map[string][]float64   `json:"prices"`
	OHLCV         map[string]OHLCVSeries `json:"ohlcv,omitempty"`
	Breadth       BreadthSeries          `json:"breadth,omitempty"`
	Dividends     map[string][]float64   `json:"dividends"`
	Splits        map[string][]float64   `json:"splits,omitempty"`
	Context       map[string][]float64   `json:"context,omitempty"`
	ContextNames  map[string]string      `json:"contextNames,omitempty"`
	FXUSDKRW      []float64              `json:"fxUsdKrw"`
	Source        string                 `json:"source"`
}

type OHLCVSeries struct {
	Open     []float64 `json:"open"`
	High     []float64 `json:"high"`
	Low      []float64 `json:"low"`
	Close    []float64 `json:"close"`
	AdjClose []float64 `json:"adjClose"`
	Volume   []float64 `json:"volume"`
}

type BreadthSeries struct {
	Advancers  []float64 `json:"advancers,omitempty"`
	Decliners  []float64 `json:"decliners,omitempty"`
	UpVolume   []float64 `json:"upVolume,omitempty"`
	DownVolume []float64 `json:"downVolume,omitempty"`
	Source     string    `json:"source,omitempty"`
}

type DataCoverage struct {
	SchemaVersion     string   `json:"schemaVersion"`
	TradingDays       int      `json:"tradingDays"`
	AssetCount        int      `json:"assetCount"`
	PriceSeries       int      `json:"priceSeries"`
	OHLCVSeries       int      `json:"ohlcvSeries"`
	DividendSeries    int      `json:"dividendSeries"`
	SplitSeries       int      `json:"splitSeries"`
	ContextSeries     int      `json:"contextSeries"`
	HasBreadth        bool     `json:"hasBreadth"`
	BreadthSource     string   `json:"breadthSource,omitempty"`
	HasFX             bool     `json:"hasFx"`
	ContextTickers    []string `json:"contextTickers"`
	QualityAssertions []string `json:"qualityAssertions"`
}

type MarketSummary struct {
	Source   string           `json:"source"`
	Start    string           `json:"start"`
	End      string           `json:"end"`
	Days     int              `json:"days"`
	Tickers  []string         `json:"tickers"`
	Periods  []BacktestPeriod `json:"periods"`
	Coverage DataCoverage     `json:"coverage"`
}

type BacktestPeriod struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

type AssetConfig struct {
	Ticker string `json:"ticker"`
	Name   string `json:"name"`
	Kind   string `json:"kind"`
}

type RegimeRule struct {
	Mode             string            `json:"mode"`
	ReferenceTicker  string            `json:"referenceTicker"`
	LookbackDays     int               `json:"lookbackDays"`
	BullThresholdPct float64           `json:"bullThresholdPct"`
	BearThresholdPct float64           `json:"bearThresholdPct"`
	BullOperator     string            `json:"bullOperator,omitempty"`
	BearOperator     string            `json:"bearOperator,omitempty"`
	BullConditions   []SignalCondition `json:"bullConditions,omitempty"`
	BearConditions   []SignalCondition `json:"bearConditions,omitempty"`
}

type SignalCondition struct {
	Indicator    string  `json:"indicator"`
	Ticker       string  `json:"ticker"`
	Comparator   string  `json:"comparator"`
	LookbackDays int     `json:"lookbackDays"`
	Threshold    float64 `json:"threshold"`
	Source       string  `json:"source,omitempty"`
}

type BonusCashflow struct {
	Date        string  `json:"date"`
	AmountKRW   float64 `json:"amountKrw"`
	Description string  `json:"description"`
}

type RecurringBonusCashflow struct {
	ID          string  `json:"id"`
	Month       int     `json:"month"`
	Day         int     `json:"day"`
	AmountKRW   float64 `json:"amountKrw"`
	StartYear   int     `json:"startYear"`
	EndYear     int     `json:"endYear"`
	Description string  `json:"description"`
}

type CashflowConfig struct {
	MonthlySalaryKRW float64                  `json:"monthlySalaryKrw"`
	SalaryDepositDay int                      `json:"salaryDepositDay"`
	Bonuses          []BonusCashflow          `json:"bonuses"`
	RecurringBonuses []RecurringBonusCashflow `json:"recurringBonuses,omitempty"`
}

type TaxModelConfig struct {
	DividendWithholdingRate          float64 `json:"dividendWithholdingRate,omitempty"`
	CapitalGainsTaxRate              float64 `json:"capitalGainsTaxRate,omitempty"`
	CapitalGainsDeductionKRW         float64 `json:"capitalGainsDeductionKrw,omitempty"`
	FinancialIncomeThresholdKRW      float64 `json:"financialIncomeThresholdKrw,omitempty"`
	ComprehensiveIncomeSurtaxEnabled bool    `json:"comprehensiveIncomeSurtaxEnabled,omitempty"`
}

type TradingCostConfig struct {
	FeeRate float64 `json:"feeRate,omitempty"`
}

type TransitionRule struct {
	From         string             `json:"from"`
	To           string             `json:"to"`
	Targets      map[string]float64 `json:"targets"`
	DurationDays int                `json:"durationDays"`
}

type StrategyConfig struct {
	ID                            string                        `json:"id"`
	Name                          string                        `json:"name"`
	Description                   string                        `json:"description"`
	Assets                        []AssetConfig                 `json:"assets"`
	Rule                          RegimeRule                    `json:"rule"`
	PortfolioTargets              map[string]map[string]float64 `json:"portfolioTargets"`
	TransitionRules               []TransitionRule              `json:"transitionRules,omitempty"`
	RebalanceIntervalDays         int                           `json:"rebalanceIntervalDays"`
	RebalanceStepPct              float64                       `json:"rebalanceStepPct"`
	OnRegimeChangeDuringRebalance string                        `json:"onRegimeChangeDuringRebalance"`
	DividendTaxRate               float64                       `json:"dividendTaxRate"`
	Cashflow                      CashflowConfig                `json:"cashflow"`
	InitialKRW                    float64                       `json:"initialKrw,omitempty"`
	InitialUSD                    float64                       `json:"initialUsd"`
	TaxModel                      TaxModelConfig                `json:"taxModel,omitempty"`
	TradingCost                   TradingCostConfig             `json:"tradingCost,omitempty"`
	Metadata                      map[string]string             `json:"metadata,omitempty"`
	ClassifierConfig              *MarketClassifierConfig       `json:"classifierConfig,omitempty"`
}

type BacktestRequest struct {
	Strategies []StrategyConfig `json:"strategies"`
	StartDate  string           `json:"startDate,omitempty"`
	EndDate    string           `json:"endDate,omitempty"`
}

type BacktestResponse struct {
	GeneratedAt   string           `json:"generatedAt"`
	MarketSummary MarketSummary    `json:"marketSummary"`
	Results       []BacktestResult `json:"results"`
}

type SeriesPoint struct {
	Date            string              `json:"date"`
	ValueUSD        float64             `json:"valueUsd"`
	ValueKRW        float64             `json:"valueKrw"`
	CashUSD         float64             `json:"cashUsd"`
	DrawdownPct     float64             `json:"drawdownPct"`
	Regime          string              `json:"regime"`
	MarketScore     float64             `json:"marketScore,omitempty"`
	RegimeInputs    *MarketRegimeInputs `json:"regimeInputs,omitempty"`
	ContributionUSD float64             `json:"contributionUsd"`
	ContributionKRW float64             `json:"contributionKrw"`
}

type BacktestResult struct {
	StrategyID            string             `json:"strategyId"`
	StrategyName          string             `json:"strategyName"`
	FinalValueUSD         float64            `json:"finalValueUsd"`
	FinalValueKRW         float64            `json:"finalValueKrw"`
	AfterTaxFinalValueKRW float64            `json:"afterTaxFinalValueKrw"`
	InvestedUSD           float64            `json:"investedUsd"`
	InvestedKRW           float64            `json:"investedKrw"`
	ContributionsUSD      float64            `json:"contributionsUsd"`
	ContributionsKRW      float64            `json:"contributionsKrw"`
	TotalReturnPct        float64            `json:"totalReturnPct"`
	CAGRPct               float64            `json:"cagrPct"`
	MaxDrawdownPct        float64            `json:"maxDrawdownPct"`
	Sharpe                float64            `json:"sharpe"`
	Sortino               float64            `json:"sortino"`
	Calmar                float64            `json:"calmar"`
	AnnualVolPct          float64            `json:"annualVolPct"`
	DividendsUSD          float64            `json:"dividendsUsd"`
	DividendsKRW          float64            `json:"dividendsKrw"`
	FeesUSD               float64            `json:"feesUsd"`
	FeesKRW               float64            `json:"feesKrw"`
	TaxesUSD              float64            `json:"taxesUsd"`
	TaxesKRW              float64            `json:"taxesKrw"`
	CapitalGainsTaxKRW    float64            `json:"capitalGainsTaxKrw"`
	DividendTaxKRW        float64            `json:"dividendTaxKrw"`
	Trades                int                `json:"trades"`
	RegimeChanges         int                `json:"regimeChanges"`
	RegimeDays            map[string]int     `json:"regimeDays"`
	Allocation            map[string]float64 `json:"allocation"`
	Series                []SeriesPoint      `json:"series"`
}

type ArenaRequest struct {
	BaseStrategy         *StrategyConfig `json:"baseStrategy"`
	BearThresholds       []float64       `json:"bearThresholds"`
	BullThresholds       []float64       `json:"bullThresholds"`
	Lookbacks            []int           `json:"lookbacks"`
	RebalanceSteps       []float64       `json:"rebalanceSteps"`
	Objective            string          `json:"objective,omitempty"`
	SearchUniverse       string          `json:"searchUniverse,omitempty"`
	BenchmarkStrategyIDs []string        `json:"benchmarkStrategyIds,omitempty"`
	AllowedAssetTickers  []string        `json:"allowedAssetTickers,omitempty"`
	CandidateAssetCounts []int           `json:"candidateAssetCounts,omitempty"`
	TransitionDurations  []int           `json:"transitionDurations,omitempty"`
	MDDLimitsPct         []float64       `json:"mddLimitsPct,omitempty"`
	AllowCash            *bool           `json:"allowCash,omitempty"`
	MaxDrawdownMustBeat  bool            `json:"maxDrawdownMustBeat,omitempty"`
	MaxCandidates        int             `json:"maxCandidates,omitempty"`
	MaxResults           int             `json:"maxResults"`
	StartDate            string          `json:"startDate,omitempty"`
	EndDate              string          `json:"endDate,omitempty"`
}

type ArenaResult struct {
	Rank                      int             `json:"rank"`
	StrategyID                string          `json:"strategyId"`
	StrategyName              string          `json:"strategyName"`
	ParameterText             string          `json:"parameterText,omitempty"`
	LookbackDays              int             `json:"lookbackDays"`
	BearThresholdPct          float64         `json:"bearThresholdPct"`
	BullThresholdPct          float64         `json:"bullThresholdPct"`
	RebalanceStepPct          float64         `json:"rebalanceStepPct"`
	FinalValueUSD             float64         `json:"finalValueUsd"`
	FinalValueKRW             float64         `json:"finalValueKrw"`
	AfterTaxFinalValueKRW     float64         `json:"afterTaxFinalValueKrw"`
	TotalReturnPct            float64         `json:"totalReturnPct"`
	CAGRPct                   float64         `json:"cagrPct"`
	MaxDrawdownPct            float64         `json:"maxDrawdownPct"`
	AnnualVolPct              float64         `json:"annualVolPct"`
	Sharpe                    float64         `json:"sharpe"`
	BeatsBenchmarks           bool            `json:"beatsBenchmarks"`
	BenchmarkFinalValueGapUSD float64         `json:"benchmarkFinalValueGapUsd"`
	BenchmarkFinalValueGapKRW float64         `json:"benchmarkFinalValueGapKrw"`
	BenchmarkDrawdownGapPct   float64         `json:"benchmarkDrawdownGapPct"`
	MDDLimitPct               float64         `json:"mddLimitPct,omitempty"`
	PassesMDDLimit            bool            `json:"passesMddLimit,omitempty"`
	AssetSet                  []string        `json:"assetSet,omitempty"`
	TransitionDurationDays    int             `json:"transitionDurationDays,omitempty"`
	Strategy                  *StrategyConfig `json:"strategy,omitempty"`
}

type ArenaResponse struct {
	GeneratedAt string        `json:"generatedAt"`
	Candidates  int           `json:"candidates"`
	Results     []ArenaResult `json:"results"`
}

type PortfolioHoldingInput struct {
	Ticker         string  `json:"ticker"`
	Quantity       float64 `json:"quantity"`
	AverageCostUSD float64 `json:"averageCostUsd"`
}

type PortfolioStateInput struct {
	CashUSD          float64                 `json:"cashUsd"`
	Holdings         []PortfolioHoldingInput `json:"holdings"`
	YTDRealizedPLKRW float64                 `json:"ytdRealizedPlKrw"`
	YTDDividendsKRW  float64                 `json:"ytdDividendsKrw"`
	YTDFeesKRW       float64                 `json:"ytdFeesKrw"`
}

type OrderSheetRequest struct {
	Strategy      *StrategyConfig     `json:"strategy,omitempty"`
	Portfolio     PortfolioStateInput `json:"portfolio"`
	RebalanceDays int                 `json:"rebalanceDays,omitempty"`
	StartDate     string              `json:"startDate,omitempty"`
	EndDate       string              `json:"endDate,omitempty"`
}

type OrderLine struct {
	Ticker           string  `json:"ticker"`
	Action           string  `json:"action"`
	Quantity         float64 `json:"quantity"`
	PriceUSD         float64 `json:"priceUsd"`
	GrossUSD         float64 `json:"grossUsd"`
	FeeUSD           float64 `json:"feeUsd"`
	FeeKRW           float64 `json:"feeKrw"`
	EstRealizedPLKRW float64 `json:"estRealizedPlKrw"`
	CurrentWeight    float64 `json:"currentWeight"`
	TargetWeight     float64 `json:"targetWeight"`
	Reason           string  `json:"reason"`
}

type OrderSheetResponse struct {
	GeneratedAt      string              `json:"generatedAt"`
	DecisionDate     string              `json:"decisionDate"`
	ExecutionDate    string              `json:"executionDate"`
	PriceBasis       string              `json:"priceBasis"`
	Regime           string              `json:"regime"`
	MarketScore      float64             `json:"marketScore"`
	RegimeInputs     *MarketRegimeInputs `json:"regimeInputs,omitempty"`
	CurrentValueUSD  float64             `json:"currentValueUsd"`
	CurrentValueKRW  float64             `json:"currentValueKrw"`
	TargetWeights    map[string]float64  `json:"targetWeights"`
	Orders           []OrderLine         `json:"orders"`
	TaxInputs        PortfolioStateInput `json:"taxInputs"`
	RebalanceDays    int                 `json:"rebalanceDays"`
	TotalBuyUSD      float64             `json:"totalBuyUsd"`
	TotalSellUSD     float64             `json:"totalSellUsd"`
	EstimatedFeesKRW float64             `json:"estimatedFeesKrw"`
	Notes            []string            `json:"notes"`
}

type rebalancePlan struct {
	regime        string
	pendingRegime string
	targets       map[string]float64
	remainingDays int
	totalDays     int
}

type portfolioState struct {
	cashUSD                float64
	shares                 map[string]float64
	averageCostUSD         map[string]float64
	lastRegime             string
	lastExecutionRegime    string
	activePlan             *rebalancePlan
	lastRebalanceIndex     int
	contributionsUSD       float64
	contributionsKRW       float64
	dividendsUSD           float64
	dividendGrossUSD       float64
	feesUSD                float64
	taxesUSD               float64
	capitalGainsTaxUSD     float64
	dividendTaxUSD         float64
	annualRealizedGainUSD  map[int]float64
	annualDividendGrossUSD map[int]float64
	taxedYears             map[int]bool
	initialKRWPaid         bool
	initialUSDPaid         bool
	trades                 int
	regimeChanges          int
	salaryPaidByMonth      map[string]bool
	bonusPaidByDate        map[string]bool
	previousSeriesValue    float64
	previousSeriesValueKRW float64
	peakValueKRW           float64
	dailyReturns           []float64
}

type cashflowContribution struct {
	usd float64
	krw float64
}

func RunBacktests(data MarketData, strategies []StrategyConfig) (BacktestResponse, error) {
	if len(strategies) == 0 {
		strategies = DefaultStrategies()
	}
	if err := validateMarketData(data); err != nil {
		return BacktestResponse{}, err
	}

	results := make([]BacktestResult, 0, len(strategies))
	for _, strategy := range strategies {
		result, err := RunStrategy(data, strategy)
		if err != nil {
			return BacktestResponse{}, err
		}
		results = append(results, result)
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].AfterTaxFinalValueKRW > results[j].AfterTaxFinalValueKRW
	})

	return BacktestResponse{
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
		MarketSummary: summarizeMarketData(data),
		Results:       results,
	}, nil
}

func RunStrategy(data MarketData, strategy StrategyConfig) (BacktestResult, error) {
	if err := validateStrategy(data, strategy); err != nil {
		return BacktestResult{}, err
	}

	state := portfolioState{
		cashUSD:                0,
		shares:                 map[string]float64{},
		averageCostUSD:         map[string]float64{},
		lastRegime:             RegimeSideways,
		lastExecutionRegime:    RegimeSideways,
		lastRebalanceIndex:     -1 << 30,
		salaryPaidByMonth:      map[string]bool{},
		bonusPaidByDate:        map[string]bool{},
		annualRealizedGainUSD:  map[int]float64{},
		annualDividendGrossUSD: map[int]float64{},
		taxedYears:             map[int]bool{},
	}
	regimeDays := newRegimeDays()
	series := make([]SeriesPoint, 0, len(data.Dates))

	for i, dateText := range data.Dates {
		date, err := time.Parse("2006-01-02", dateText)
		if err != nil {
			return BacktestResult{}, err
		}
		dailyContribution := applyInitialCashflow(&state, strategy, data.FXUSDKRW[i])
		regularContribution := applyCashflows(&state, strategy.Cashflow, date, data.FXUSDKRW[i])
		dailyContribution.usd += regularContribution.usd
		dailyContribution.krw += regularContribution.krw
		applyDividends(&state, data, strategy, i)

		classifierSnapshot := ClassifyMarketRegimeWithConfig(data, i, strategy.ClassifierConfig)
		marketScore := float64(classifierSnapshot.Score)
		inputs := classifierSnapshot.Inputs
		regimeInputs := &inputs
		regime := ""
		if strategy.Rule.Mode == RegimeRuleMarketClassifier {
			regime = classifierSnapshot.Regime
		} else {
			regime = DetectRegime(data, strategy.Rule, i)
		}
		regimeDays[regime]++
		forceRebalance := false
		executionRegime := state.lastRegime
		if i == 0 {
			state.lastRegime = regime
		} else {
			if state.lastRebalanceIndex == -1<<30 {
				state.lastExecutionRegime = executionRegime
				state.activePlan = newRebalancePlan(strategy, executionRegime, executionRegime)
				forceRebalance = true
			} else if executionRegime != state.lastExecutionRegime {
				previousRegime := state.lastExecutionRegime
				state.regimeChanges++
				state.activePlan = handleRegimeChangeDuringRebalance(&state, data, strategy, i, previousRegime, executionRegime)
				state.lastExecutionRegime = executionRegime
				forceRebalance = true
			} else if state.activePlan == nil && i-state.lastRebalanceIndex >= clampInterval(strategy.RebalanceIntervalDays) {
				state.activePlan = newRebalancePlan(strategy, executionRegime, executionRegime)
				forceRebalance = true
			}

			if state.activePlan != nil && (forceRebalance || state.activePlan.remainingDays > 0 || i-state.lastRebalanceIndex >= clampInterval(strategy.RebalanceIntervalDays)) {
				executeRebalanceStep(&state, data, strategy, i, date, state.activePlan)
				state.lastRebalanceIndex = i
				if rebalanceComplete(state, data, strategy, i, state.activePlan) {
					pending := state.activePlan.pendingRegime
					state.activePlan = nil
					if pending != "" && pending != executionRegime {
						state.activePlan = newRebalancePlan(strategy, executionRegime, pending)
					}
				}
			}
			state.lastRegime = regime
		}
		if isTaxSettlementDay(data, i, date) {
			applyAnnualTaxes(&state, strategy, date.Year(), data.FXUSDKRW[i])
		}

		value := portfolioValue(state, data, i)
		valueKRW := value * data.FXUSDKRW[i]
		if state.previousSeriesValueKRW > 0 {
			state.dailyReturns = append(state.dailyReturns, (valueKRW-state.previousSeriesValueKRW-dailyContribution.krw)/state.previousSeriesValueKRW)
		}
		state.previousSeriesValue = value
		state.previousSeriesValueKRW = valueKRW
		if valueKRW > state.peakValueKRW {
			state.peakValueKRW = valueKRW
		}
		drawdownPct := 0.0
		if state.peakValueKRW > 0 {
			drawdownPct = (valueKRW/state.peakValueKRW - 1) * 100
		}
		series = append(series, SeriesPoint{
			Date:            dateText,
			ValueUSD:        round2(value),
			ValueKRW:        round0(valueKRW),
			CashUSD:         round2(state.cashUSD),
			DrawdownPct:     round2(drawdownPct),
			Regime:          regime,
			MarketScore:     round2(marketScore),
			RegimeInputs:    regimeInputs,
			ContributionUSD: round2(dailyContribution.usd),
			ContributionKRW: round0(dailyContribution.krw),
		})
	}

	finalValue := portfolioValue(state, data, len(data.Dates)-1)
	finalFx := data.FXUSDKRW[len(data.FXUSDKRW)-1]
	finalValueKRW := finalValue * finalFx
	invested := state.contributionsUSD
	investedKRW := state.contributionsKRW
	years := yearsBetween(data.Dates[0], data.Dates[len(data.Dates)-1])
	totalReturnPct := 0.0
	cagrPct := 0.0
	if investedKRW > 0 {
		totalReturnPct = (finalValueKRW/investedKRW - 1) * 100
		if years > 0 {
			cagrPct = (math.Pow(finalValueKRW/investedKRW, 1/years) - 1) * 100
		}
	}

	return BacktestResult{
		StrategyID:            strategy.ID,
		StrategyName:          strategy.Name,
		FinalValueUSD:         round2(finalValue),
		FinalValueKRW:         round0(finalValueKRW),
		AfterTaxFinalValueKRW: round0(finalValueKRW),
		InvestedUSD:           round2(invested),
		InvestedKRW:           round0(investedKRW),
		ContributionsUSD:      round2(state.contributionsUSD),
		ContributionsKRW:      round0(state.contributionsKRW),
		TotalReturnPct:        round2(totalReturnPct),
		CAGRPct:               round2(cagrPct),
		MaxDrawdownPct:        round2(maxDrawdown(series)),
		Sharpe:                round2(sharpeRatio(state.dailyReturns)),
		Sortino:               round2(sortinoRatio(state.dailyReturns)),
		Calmar:                round2(calmarRatio(cagrPct, maxDrawdown(series))),
		AnnualVolPct:          round2(annualizedVolatilityPct(state.dailyReturns)),
		DividendsUSD:          round2(state.dividendsUSD),
		DividendsKRW:          round0(state.dividendsUSD * finalFx),
		FeesUSD:               round2(state.feesUSD),
		FeesKRW:               round0(state.feesUSD * finalFx),
		TaxesUSD:              round2(state.taxesUSD + state.dividendTaxUSD),
		TaxesKRW:              round0((state.taxesUSD + state.dividendTaxUSD) * finalFx),
		CapitalGainsTaxKRW:    round0(state.capitalGainsTaxUSD * finalFx),
		DividendTaxKRW:        round0(state.dividendTaxUSD * finalFx),
		Trades:                state.trades,
		RegimeChanges:         state.regimeChanges,
		RegimeDays:            regimeDays,
		Allocation:            finalAllocation(state, data, len(data.Dates)-1),
		Series:                series,
	}, nil
}

func RunArena(data MarketData, request ArenaRequest) (ArenaResponse, error) {
	if err := validateMarketData(data); err != nil {
		return ArenaResponse{}, err
	}
	base := DefaultStrategies()[0]
	if request.BaseStrategy != nil {
		base = *request.BaseStrategy
	}
	if request.Objective == "beat_return_and_drawdown" || request.SearchUniverse == "loaded_etfs_all" || len(request.BenchmarkStrategyIDs) > 0 {
		return RunTransitionArena(data, base, request)
	}
	if base.Rule.Mode == RegimeRuleMarketClassifier || len(base.TransitionRules) > 0 {
		return RunTransitionArena(data, base, request)
	}
	if len(request.BearThresholds) == 0 {
		request.BearThresholds = []float64{-7, -6, -5, -4}
	}
	if len(request.BullThresholds) == 0 {
		request.BullThresholds = []float64{2, 3, 4}
	}
	if len(request.Lookbacks) == 0 {
		request.Lookbacks = []int{20, 40, 60, 90}
	}
	if len(request.RebalanceSteps) == 0 {
		request.RebalanceSteps = []float64{1, 0.5, 0.25}
	}
	if request.MaxResults <= 0 {
		request.MaxResults = 12
	}

	type job struct {
		strategy StrategyConfig
	}
	jobs := make(chan job)
	results := make(chan ArenaResult)
	var wg sync.WaitGroup
	workers := max(1, runtime.NumCPU())
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range jobs {
				result, err := RunStrategy(data, item.strategy)
				if err != nil {
					continue
				}
				results <- ArenaResult{
					StrategyID:            item.strategy.ID,
					StrategyName:          item.strategy.Name,
					ParameterText:         "기준/기간 조합",
					LookbackDays:          item.strategy.Rule.LookbackDays,
					BearThresholdPct:      item.strategy.Rule.BearThresholdPct,
					BullThresholdPct:      item.strategy.Rule.BullThresholdPct,
					RebalanceStepPct:      item.strategy.RebalanceStepPct,
					FinalValueUSD:         result.FinalValueUSD,
					FinalValueKRW:         result.FinalValueKRW,
					AfterTaxFinalValueKRW: result.AfterTaxFinalValueKRW,
					TotalReturnPct:        result.TotalReturnPct,
					CAGRPct:               result.CAGRPct,
					MaxDrawdownPct:        result.MaxDrawdownPct,
					AnnualVolPct:          result.AnnualVolPct,
					Sharpe:                result.Sharpe,
					Strategy:              strategyPointer(item.strategy),
				}
			}
		}()
	}

	candidates := 0
	go func() {
		for _, bear := range request.BearThresholds {
			for _, bull := range request.BullThresholds {
				for _, lookback := range request.Lookbacks {
					for _, step := range request.RebalanceSteps {
						strategy := base
						strategy.ID = base.ID + "-arena"
						strategy.Name = base.Name + " Arena"
						strategy.Rule = applyArenaRuleParams(strategy.Rule, bear, bull, lookback)
						strategy.RebalanceStepPct = step
						candidates++
						jobs <- job{strategy: strategy}
					}
				}
			}
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	ranked := make([]ArenaResult, 0)
	for result := range results {
		ranked = append(ranked, result)
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].AfterTaxFinalValueKRW == ranked[j].AfterTaxFinalValueKRW {
			return ranked[i].MaxDrawdownPct > ranked[j].MaxDrawdownPct
		}
		return ranked[i].AfterTaxFinalValueKRW > ranked[j].AfterTaxFinalValueKRW
	})
	for i := range ranked {
		ranked[i].Rank = i + 1
	}
	if len(ranked) > request.MaxResults {
		ranked = ranked[:request.MaxResults]
	}
	return ArenaResponse{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Candidates:  candidates,
		Results:     ranked,
	}, nil
}

func BuildOrderSheet(data MarketData, request OrderSheetRequest) (OrderSheetResponse, error) {
	if err := validateMarketData(data); err != nil {
		return OrderSheetResponse{}, err
	}
	strategy := DefaultStrategies()[0]
	if request.Strategy != nil {
		strategy = *request.Strategy
	}
	if err := validateStrategy(data, strategy); err != nil {
		return OrderSheetResponse{}, err
	}
	rebalanceDays := request.RebalanceDays
	if rebalanceDays <= 0 {
		rebalanceDays = 1
	}
	decisionIndex := len(data.Dates) - 1
	executionIndex := decisionIndex
	executionDate := data.Dates[decisionIndex]
	notes := []string{
		"추천만 제공하며 증권사 API 연결이나 주문 실행은 하지 않습니다.",
		"부분 리밸런싱 중 국면이 바뀌면 현재 보유 수량 기준으로 다시 계산해야 합니다.",
	}
	if decisionIndex+1 < len(data.Dates) {
		executionIndex = decisionIndex + 1
		executionDate = data.Dates[executionIndex]
	} else {
		notes = append(notes, "다음 거래일 가격이 없어 최신 데이터와 같은 가격 기준으로 주문 수량을 산정했습니다.")
	}
	snapshot := ClassifyMarketRegimeWithConfig(data, decisionIndex, strategy.ClassifierConfig)
	regime := snapshot.Regime
	if strategy.Rule.Mode != RegimeRuleMarketClassifier {
		regime = DetectRegime(data, strategy.Rule, decisionIndex)
	}
	targets := normalizedTargets(strategy.PortfolioTargets[regime])
	currentValues := map[string]float64{CashTicker: request.Portfolio.CashUSD}
	currentValueUSD := request.Portfolio.CashUSD
	avgCost := map[string]float64{}
	for _, holding := range request.Portfolio.Holdings {
		if holding.Quantity <= 0 || holding.Ticker == "" {
			continue
		}
		price := priceAt(data, holding.Ticker, executionIndex)
		value := holding.Quantity * price
		currentValues[holding.Ticker] += value
		currentValueUSD += value
		avgCost[holding.Ticker] = holding.AverageCostUSD
	}
	if currentValueUSD <= 0 {
		return OrderSheetResponse{}, errors.New("current portfolio value must be positive")
	}
	orders := []OrderLine{}
	feeRate := tradingFeeRate(strategy)
	fx := data.FXUSDKRW[executionIndex]
	totalBuy := 0.0
	totalSell := 0.0
	totalFeesKRW := 0.0
	tickerSet := orderTickerSet(strategy, request.Portfolio.Holdings, targets)
	sort.Strings(tickerSet)
	for _, ticker := range tickerSet {
		if ticker == CashTicker {
			continue
		}
		price := priceAt(data, ticker, executionIndex)
		if price <= 0 {
			continue
		}
		current := currentValues[ticker]
		target := currentValueUSD * targets[ticker]
		delta := (target - current) / float64(rebalanceDays)
		if math.Abs(delta) < 1 {
			continue
		}
		action := "buy"
		gross := delta
		reason := "목표 비중까지 분할 매수"
		realizedPLKRW := 0.0
		if delta < 0 {
			action = "sell"
			gross = math.Min(-delta, current)
			reason = "목표 비중까지 분할 매도"
			realizedPLKRW = (gross / price) * (price - avgCost[ticker]) * fx
			totalSell += gross
		} else {
			totalBuy += gross
		}
		feeUSD := gross * feeRate
		totalFeesKRW += feeUSD * fx
		orders = append(orders, OrderLine{
			Ticker:           ticker,
			Action:           action,
			Quantity:         round4(gross / price),
			PriceUSD:         round2(price),
			GrossUSD:         round2(gross),
			FeeUSD:           round2(feeUSD),
			FeeKRW:           round0(feeUSD * fx),
			EstRealizedPLKRW: round0(realizedPLKRW),
			CurrentWeight:    round4(current / currentValueUSD),
			TargetWeight:     round4(targets[ticker]),
			Reason:           reason,
		})
	}
	return OrderSheetResponse{
		GeneratedAt:      time.Now().UTC().Format(time.RFC3339),
		DecisionDate:     data.Dates[decisionIndex],
		ExecutionDate:    executionDate,
		PriceBasis:       "aligned close/adjusted-close basis",
		Regime:           regime,
		MarketScore:      round2(float64(snapshot.Score)),
		RegimeInputs:     &snapshot.Inputs,
		CurrentValueUSD:  round2(currentValueUSD),
		CurrentValueKRW:  round0(currentValueUSD * fx),
		TargetWeights:    targets,
		Orders:           orders,
		TaxInputs:        request.Portfolio,
		RebalanceDays:    rebalanceDays,
		TotalBuyUSD:      round2(totalBuy),
		TotalSellUSD:     round2(totalSell),
		EstimatedFeesKRW: round0(totalFeesKRW),
		Notes:            notes,
	}, nil
}

func orderTickerSet(strategy StrategyConfig, holdings []PortfolioHoldingInput, targets map[string]float64) []string {
	set := map[string]bool{}
	for _, asset := range strategy.Assets {
		set[asset.Ticker] = true
	}
	for _, holding := range holdings {
		if holding.Ticker != "" {
			set[holding.Ticker] = true
		}
	}
	for ticker := range targets {
		set[ticker] = true
	}
	tickers := make([]string, 0, len(set))
	for ticker := range set {
		tickers = append(tickers, ticker)
	}
	return tickers
}

func applyArenaRuleParams(rule RegimeRule, bear float64, bull float64, lookback int) RegimeRule {
	rule.BearThresholdPct = bear
	rule.BullThresholdPct = bull
	rule.LookbackDays = lookback
	for i := range rule.BullConditions {
		if rule.BullConditions[i].Source != "context" {
			rule.BullConditions[i].Threshold = bull
			rule.BullConditions[i].LookbackDays = lookback
			break
		}
	}
	for i := range rule.BearConditions {
		if rule.BearConditions[i].Source != "context" {
			rule.BearConditions[i].Threshold = bear
			rule.BearConditions[i].LookbackDays = lookback
			break
		}
	}
	return rule
}

func DetectRegime(data MarketData, rule RegimeRule, index int) string {
	if rule.Mode == RegimeRuleBuyHold {
		return RegimeBull
	}
	if rule.Mode == RegimeRuleMarketClassifier {
		return ClassifyMarketRegime(data, index).Regime
	}
	if len(rule.BullConditions) > 0 || len(rule.BearConditions) > 0 {
		if evaluateConditionGroup(data, rule.BullConditions, rule.BullOperator, index, rule.LookbackDays) {
			return RegimeBull
		}
		if evaluateConditionGroup(data, rule.BearConditions, rule.BearOperator, index, rule.LookbackDays) {
			return RegimeBear
		}
		return RegimeSideways
	}

	lookback := max(2, rule.LookbackDays)
	series := data.Prices[rule.ReferenceTicker]
	if len(series) == 0 || index < lookback || index >= len(series) {
		return RegimeSideways
	}

	var signal float64
	switch rule.Mode {
	case "lookback_return":
		base := series[index-lookback]
		if base <= 0 {
			return RegimeSideways
		}
		signal = (series[index]/base - 1) * 100
	default:
		sum := 0.0
		for j := index - lookback + 1; j <= index; j++ {
			sum += series[j]
		}
		ma := sum / float64(lookback)
		if ma <= 0 {
			return RegimeSideways
		}
		signal = (series[index]/ma - 1) * 100
	}

	if signal >= rule.BullThresholdPct {
		return RegimeBull
	}
	if signal <= rule.BearThresholdPct {
		return RegimeBear
	}
	return RegimeSideways
}

func evaluateConditionGroup(data MarketData, conditions []SignalCondition, operator string, index int, defaultLookback int) bool {
	if len(conditions) == 0 {
		return false
	}
	if operator == "or" {
		for _, condition := range conditions {
			if evaluateSignalCondition(data, condition, index, defaultLookback) {
				return true
			}
		}
		return false
	}
	for _, condition := range conditions {
		if !evaluateSignalCondition(data, condition, index, defaultLookback) {
			return false
		}
	}
	return true
}

func evaluateSignalCondition(data MarketData, condition SignalCondition, index int, defaultLookback int) bool {
	lookback := condition.LookbackDays
	if lookback <= 0 {
		lookback = defaultLookback
	}
	lookback = max(2, lookback)
	series := signalSeries(data, condition)
	if len(series) == 0 || index < lookback || index >= len(series) {
		return false
	}
	value, ok := signalValue(series, condition.Indicator, index, lookback)
	if !ok {
		return false
	}
	return compareSignal(value, condition.Comparator, condition.Threshold)
}

func signalSeries(data MarketData, condition SignalCondition) []float64 {
	if condition.Source == "context" {
		return data.Context[condition.Ticker]
	}
	if series, ok := data.Prices[condition.Ticker]; ok {
		return series
	}
	return data.Context[condition.Ticker]
}

func signalValue(series []float64, indicator string, index int, lookback int) (float64, bool) {
	switch indicator {
	case "lookback_return":
		base := series[index-lookback]
		if base <= 0 {
			return 0, false
		}
		return (series[index]/base - 1) * 100, true
	case "price_above_ma", "ma_deviation":
		ma := mean(series[index-lookback+1 : index+1])
		if ma <= 0 {
			return 0, false
		}
		return (series[index]/ma - 1) * 100, true
	case "drawdown":
		peak := maxFloat(series[index-lookback+1 : index+1])
		if peak <= 0 {
			return 0, false
		}
		return (series[index]/peak - 1) * 100, true
	case "volatility":
		return annualizedVolatilityPct(simpleReturns(series[index-lookback : index+1])), true
	case "rsi":
		return rsi(series[index-lookback : index+1]), true
	case "context_level":
		return series[index], true
	case "context_change":
		base := series[index-lookback]
		if base == 0 {
			return 0, false
		}
		return (series[index]/base - 1) * 100, true
	default:
		base := series[index-lookback]
		if base <= 0 {
			return 0, false
		}
		return (series[index]/base - 1) * 100, true
	}
}

func compareSignal(value float64, comparator string, threshold float64) bool {
	switch comparator {
	case "lt":
		return value < threshold
	case "lte":
		return value <= threshold
	case "gt":
		return value > threshold
	default:
		return value >= threshold
	}
}

func simpleReturns(series []float64) []float64 {
	if len(series) < 2 {
		return []float64{}
	}
	returns := make([]float64, 0, len(series)-1)
	for i := 1; i < len(series); i++ {
		if series[i-1] == 0 {
			continue
		}
		returns = append(returns, series[i]/series[i-1]-1)
	}
	return returns
}

func rsi(series []float64) float64 {
	if len(series) < 2 {
		return 50
	}
	gain := 0.0
	loss := 0.0
	for i := 1; i < len(series); i++ {
		change := series[i] - series[i-1]
		if change >= 0 {
			gain += change
		} else {
			loss -= change
		}
	}
	if loss == 0 {
		return 100
	}
	rs := gain / loss
	return 100 - 100/(1+rs)
}

func mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, value := range values {
		sum += value
	}
	return sum / float64(len(values))
}

func maxFloat(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	result := values[0]
	for _, value := range values[1:] {
		if value > result {
			result = value
		}
	}
	return result
}

func applyInitialCashflow(state *portfolioState, strategy StrategyConfig, fxUsdKrw float64) cashflowContribution {
	if fxUsdKrw <= 0 {
		return cashflowContribution{}
	}
	contribution := cashflowContribution{}
	initialKRW := strategy.InitialKRW
	if initialKRW < 0 {
		initialKRW = 0
	}
	if initialKRW > 0 && !state.initialKRWPaid {
		usd := initialKRW / fxUsdKrw
		state.cashUSD += usd
		state.contributionsUSD += usd
		state.contributionsKRW += initialKRW
		state.initialKRWPaid = true
		contribution.usd += usd
		contribution.krw += initialKRW
	}
	if strategy.InitialUSD > 0 && !state.initialUSDPaid {
		state.cashUSD += strategy.InitialUSD
		state.contributionsUSD += strategy.InitialUSD
		state.contributionsKRW += strategy.InitialUSD * fxUsdKrw
		state.initialUSDPaid = true
		contribution.usd += strategy.InitialUSD
		contribution.krw += strategy.InitialUSD * fxUsdKrw
	}
	return contribution
}

func applyCashflows(state *portfolioState, cashflow CashflowConfig, date time.Time, fxUsdKrw float64) cashflowContribution {
	if fxUsdKrw <= 0 {
		return cashflowContribution{}
	}
	contribution := cashflowContribution{}
	depositDay := cashflow.SalaryDepositDay
	if depositDay <= 0 {
		depositDay = DefaultSalaryDepositDay
	}
	monthKey := date.Format("2006-01")
	if cashflow.MonthlySalaryKRW > 0 && date.Day() >= depositDay && !state.salaryPaidByMonth[monthKey] {
		usd := cashflow.MonthlySalaryKRW / fxUsdKrw
		state.cashUSD += usd
		state.contributionsUSD += usd
		state.contributionsKRW += cashflow.MonthlySalaryKRW
		contribution.usd += usd
		contribution.krw += cashflow.MonthlySalaryKRW
		state.salaryPaidByMonth[monthKey] = true
	}
	for _, bonus := range cashflow.Bonuses {
		bonusDate, err := time.Parse("2006-01-02", bonus.Date)
		if bonus.AmountKRW <= 0 || err != nil ||
			bonusDate.Year() != date.Year() ||
			bonusDate.Month() != date.Month() ||
			date.Day() < bonusDate.Day() ||
			state.bonusPaidByDate[bonus.Date] {
			continue
		}
		usd := bonus.AmountKRW / fxUsdKrw
		state.cashUSD += usd
		state.contributionsUSD += usd
		state.contributionsKRW += bonus.AmountKRW
		contribution.usd += usd
		contribution.krw += bonus.AmountKRW
		state.bonusPaidByDate[bonus.Date] = true
	}
	for _, bonus := range cashflow.RecurringBonuses {
		if bonus.AmountKRW <= 0 || bonus.Month <= 0 || bonus.Day <= 0 {
			continue
		}
		year := date.Year()
		startYear := bonus.StartYear
		endYear := bonus.EndYear
		if startYear == 0 {
			startYear = year
		}
		if endYear == 0 {
			endYear = year
		}
		if year < startYear || year > endYear || int(date.Month()) != bonus.Month || date.Day() < bonus.Day {
			continue
		}
		id := bonus.ID
		if id == "" {
			id = bonus.Description
		}
		key := id + ":" + date.Format("2006-01")
		if state.bonusPaidByDate[key] {
			continue
		}
		usd := bonus.AmountKRW / fxUsdKrw
		state.cashUSD += usd
		state.contributionsUSD += usd
		state.contributionsKRW += bonus.AmountKRW
		contribution.usd += usd
		contribution.krw += bonus.AmountKRW
		state.bonusPaidByDate[key] = true
	}
	return contribution
}

func applyDividends(state *portfolioState, data MarketData, strategy StrategyConfig, index int) {
	rate := dividendWithholdingRate(strategy)
	taxMultiplier := 1 - rate
	year := timeFromDateText(data.Dates[index]).Year()
	for _, asset := range strategy.Assets {
		dividends := data.Dividends[asset.Ticker]
		if index >= len(dividends) || dividends[index] <= 0 {
			continue
		}
		gross := state.shares[asset.Ticker] * dividends[index]
		withheld := gross * rate
		net := gross * taxMultiplier
		if net > 0 {
			state.cashUSD += net
			state.dividendsUSD += net
			state.dividendGrossUSD += gross
			state.dividendTaxUSD += withheld
			state.annualDividendGrossUSD[year] += gross
		}
	}
}

func applyAnnualTaxes(state *portfolioState, strategy StrategyConfig, year int, fxUsdKrw float64) {
	if year == 0 || fxUsdKrw <= 0 || state.taxedYears[year] {
		return
	}
	state.taxedYears[year] = true
	tax := effectiveTaxModel(strategy)
	realizedGainKRW := state.annualRealizedGainUSD[year] * fxUsdKrw
	taxableGainKRW := math.Max(0, realizedGainKRW-tax.CapitalGainsDeductionKRW)
	capitalTaxKRW := taxableGainKRW * tax.CapitalGainsTaxRate
	dividendExtraTaxKRW := 0.0
	if tax.ComprehensiveIncomeSurtaxEnabled {
		dividendIncomeKRW := state.annualDividendGrossUSD[year] * fxUsdKrw
		if dividendIncomeKRW > tax.FinancialIncomeThresholdKRW {
			excess := dividendIncomeKRW - tax.FinancialIncomeThresholdKRW
			dividendExtraTaxKRW = excess * comprehensiveSurtaxRate(annualLaborIncomeKRW(strategy.Cashflow, year))
		}
	}
	totalTaxUSD := (capitalTaxKRW + dividendExtraTaxKRW) / fxUsdKrw
	if totalTaxUSD <= 0 {
		return
	}
	state.cashUSD -= totalTaxUSD
	state.taxesUSD += totalTaxUSD
	state.capitalGainsTaxUSD += capitalTaxKRW / fxUsdKrw
	state.dividendTaxUSD += dividendExtraTaxKRW / fxUsdKrw
}

func isTaxSettlementDay(data MarketData, index int, date time.Time) bool {
	if index == len(data.Dates)-1 {
		return true
	}
	next := timeFromDateText(data.Dates[index+1])
	return next.Year() != date.Year()
}

func annualLaborIncomeKRW(cashflow CashflowConfig, year int) float64 {
	total := cashflow.MonthlySalaryKRW * 12
	for _, bonus := range cashflow.Bonuses {
		date, err := time.Parse("2006-01-02", bonus.Date)
		if err == nil && date.Year() == year {
			total += bonus.AmountKRW
		}
	}
	for _, bonus := range cashflow.RecurringBonuses {
		startYear := bonus.StartYear
		endYear := bonus.EndYear
		if startYear == 0 {
			startYear = year
		}
		if endYear == 0 {
			endYear = year
		}
		if year >= startYear && year <= endYear {
			total += bonus.AmountKRW
		}
	}
	return total
}

func comprehensiveSurtaxRate(laborIncomeKRW float64) float64 {
	switch {
	case laborIncomeKRW >= 150_000_000:
		return 0.099
	case laborIncomeKRW >= 88_000_000:
		return 0.066
	case laborIncomeKRW >= 46_000_000:
		return 0.033
	default:
		return 0.011
	}
}

func effectiveTaxModel(strategy StrategyConfig) TaxModelConfig {
	tax := strategy.TaxModel
	if tax.DividendWithholdingRate <= 0 {
		tax.DividendWithholdingRate = strategy.DividendTaxRate
	}
	if tax.DividendWithholdingRate <= 0 {
		tax.DividendWithholdingRate = DefaultDividendWithholdingRate
	}
	if tax.CapitalGainsTaxRate <= 0 {
		tax.CapitalGainsTaxRate = DefaultForeignStockCapitalGainsTaxRate
	}
	if tax.CapitalGainsDeductionKRW <= 0 {
		tax.CapitalGainsDeductionKRW = DefaultForeignStockCapitalGainsDeductionKRW
	}
	if tax.FinancialIncomeThresholdKRW <= 0 {
		tax.FinancialIncomeThresholdKRW = DefaultFinancialIncomeThresholdKRW
	}
	if !strategy.TaxModel.ComprehensiveIncomeSurtaxEnabled {
		tax.ComprehensiveIncomeSurtaxEnabled = true
	}
	return tax
}

func dividendWithholdingRate(strategy StrategyConfig) float64 {
	return clamp(effectiveTaxModel(strategy).DividendWithholdingRate, 0, 0.8)
}

func tradingFeeRate(strategy StrategyConfig) float64 {
	if strategy.TradingCost.FeeRate > 0 {
		return strategy.TradingCost.FeeRate
	}
	return TossTradingFeeRate
}

func newRegimeDays() map[string]int {
	return map[string]int{
		RegimeStrongBull: 0,
		RegimeBull:       0,
		RegimeSideways:   0,
		RegimeBear:       0,
		RegimeStrongBear: 0,
	}
}

func newRebalancePlan(strategy StrategyConfig, fromRegime string, toRegime string) *rebalancePlan {
	if rule, ok := findTransitionRule(strategy, fromRegime, toRegime); ok {
		duration := max(1, rule.DurationDays)
		return &rebalancePlan{
			regime:        toRegime,
			targets:       normalizedTargets(rule.Targets),
			remainingDays: duration,
			totalDays:     duration,
		}
	}
	return &rebalancePlan{regime: toRegime}
}

func findTransitionRule(strategy StrategyConfig, fromRegime string, toRegime string) (TransitionRule, bool) {
	for _, rule := range strategy.TransitionRules {
		if rule.From == fromRegime && rule.To == toRegime {
			return rule, true
		}
	}
	return TransitionRule{}, false
}

func planTargets(strategy StrategyConfig, plan *rebalancePlan) map[string]float64 {
	if plan != nil && len(plan.targets) > 0 {
		return plan.targets
	}
	if plan != nil {
		if targets, ok := strategy.PortfolioTargets[plan.regime]; ok {
			return normalizedTargets(targets)
		}
	}
	return normalizedTargets(map[string]float64{CashTicker: 1})
}

func handleRegimeChangeDuringRebalance(state *portfolioState, data MarketData, strategy StrategyConfig, index int, previousRegime string, newRegime string) *rebalancePlan {
	if len(strategy.TransitionRules) > 0 {
		return newRebalancePlan(strategy, previousRegime, newRegime)
	}
	if state.activePlan == nil {
		return newRebalancePlan(strategy, previousRegime, newRegime)
	}
	switch strategy.OnRegimeChangeDuringRebalance {
	case "finish":
		state.activePlan.pendingRegime = newRegime
		return state.activePlan
	case "cancel_to_cash":
		for _, asset := range strategy.Assets {
			sellAssetValue(state, data, strategy, index, timeFromDateText(data.Dates[index]), asset.Ticker, state.shares[asset.Ticker]*priceAt(data, asset.Ticker, index))
		}
		return newRebalancePlan(strategy, previousRegime, newRegime)
	default:
		return newRebalancePlan(strategy, previousRegime, newRegime)
	}
}

func executeRebalanceStep(state *portfolioState, data MarketData, strategy StrategyConfig, index int, date time.Time, plan *rebalancePlan) {
	total := portfolioValue(*state, data, index)
	if total <= 0 {
		return
	}
	targets := planTargets(strategy, plan)
	step := clamp(strategy.RebalanceStepPct, 0.01, 1)
	if plan.remainingDays > 0 {
		step = clamp(1/float64(plan.remainingDays), 0.01, 1)
	}

	for _, asset := range strategy.Assets {
		price := priceAt(data, asset.Ticker, index)
		if price <= 0 {
			continue
		}
		currentValue := state.shares[asset.Ticker] * price
		targetValue := total * targets[asset.Ticker]
		delta := targetValue - currentValue
		if delta >= -0.01 {
			continue
		}
		sellValue := math.Min(-delta*step, currentValue)
		if sellValue <= 0 {
			continue
		}
		sellAssetValue(state, data, strategy, index, date, asset.Ticker, sellValue)
	}

	for _, asset := range strategy.Assets {
		price := priceAt(data, asset.Ticker, index)
		if price <= 0 || state.cashUSD <= 0 {
			continue
		}
		currentValue := state.shares[asset.Ticker] * price
		targetValue := total * targets[asset.Ticker]
		delta := targetValue - currentValue
		if delta <= 0.01 {
			continue
		}
		buyValue := math.Min(delta*step, state.cashUSD)
		if buyValue <= 0 {
			continue
		}
		buyAssetValue(state, data, strategy, index, asset.Ticker, buyValue)
	}
	if plan.remainingDays > 0 {
		plan.remainingDays--
	}
}

func buyAssetValue(state *portfolioState, data MarketData, strategy StrategyConfig, index int, ticker string, desiredNotionalUSD float64) {
	price := priceAt(data, ticker, index)
	if price <= 0 || desiredNotionalUSD <= 0 || state.cashUSD <= 0 {
		return
	}
	feeRate := tradingFeeRate(strategy)
	notional := math.Min(desiredNotionalUSD, state.cashUSD/(1+feeRate))
	if notional <= 0 {
		return
	}
	fee := notional * feeRate
	shares := notional / price
	currentShares := state.shares[ticker]
	totalShares := currentShares + shares
	if totalShares > 0 {
		state.averageCostUSD[ticker] = ((currentShares * state.averageCostUSD[ticker]) + notional) / totalShares
	}
	state.shares[ticker] = totalShares
	state.cashUSD -= notional + fee
	state.feesUSD += fee
	state.trades++
}

func sellAssetValue(state *portfolioState, data MarketData, strategy StrategyConfig, index int, date time.Time, ticker string, desiredNotionalUSD float64) {
	price := priceAt(data, ticker, index)
	heldShares := state.shares[ticker]
	if price <= 0 || desiredNotionalUSD <= 0 || heldShares <= 0 {
		return
	}
	notional := math.Min(desiredNotionalUSD, heldShares*price)
	if notional <= 0 {
		return
	}
	sharesSold := notional / price
	fee := notional * tradingFeeRate(strategy)
	state.shares[ticker] = math.Max(0, heldShares-sharesSold)
	if state.shares[ticker] == 0 {
		delete(state.shares, ticker)
	}
	state.cashUSD += notional - fee
	state.feesUSD += fee
	state.annualRealizedGainUSD[date.Year()] += sharesSold * (price - state.averageCostUSD[ticker])
	state.trades++
}

func rebalanceComplete(state portfolioState, data MarketData, strategy StrategyConfig, index int, plan *rebalancePlan) bool {
	if plan.remainingDays > 0 {
		return false
	}
	total := portfolioValue(state, data, index)
	if total <= 0 {
		return true
	}
	targets := planTargets(strategy, plan)
	maxGap := math.Abs(state.cashUSD - total*targets[CashTicker])
	for _, asset := range strategy.Assets {
		price := priceAt(data, asset.Ticker, index)
		gap := math.Abs(state.shares[asset.Ticker]*price - total*targets[asset.Ticker])
		if gap > maxGap {
			maxGap = gap
		}
	}
	return maxGap/total < 0.01 || strategy.RebalanceStepPct >= 0.999
}

func portfolioValue(state portfolioState, data MarketData, index int) float64 {
	total := state.cashUSD
	for ticker, shares := range state.shares {
		total += shares * priceAt(data, ticker, index)
	}
	return total
}

func priceAt(data MarketData, ticker string, index int) float64 {
	series := data.Prices[ticker]
	if index < 0 || index >= len(series) {
		return 0
	}
	return series[index]
}

func normalizedTargets(target map[string]float64) map[string]float64 {
	out := map[string]float64{}
	sum := 0.0
	for ticker, weight := range target {
		if weight <= 0 {
			continue
		}
		out[ticker] = weight
		sum += weight
	}
	if sum <= 0 {
		out[CashTicker] = 1
		return out
	}
	for ticker, weight := range out {
		out[ticker] = weight / sum
	}
	return out
}

func finalAllocation(state portfolioState, data MarketData, index int) map[string]float64 {
	total := portfolioValue(state, data, index)
	allocation := map[string]float64{CashTicker: 1}
	if total <= 0 {
		return allocation
	}
	allocation[CashTicker] = round4(state.cashUSD / total)
	for ticker, shares := range state.shares {
		allocation[ticker] = round4(shares * priceAt(data, ticker, index) / total)
	}
	return allocation
}

func maxDrawdown(series []SeriesPoint) float64 {
	peak := 0.0
	maxDD := 0.0
	for _, point := range series {
		value := point.ValueKRW
		if value <= 0 {
			value = point.ValueUSD
		}
		if value > peak {
			peak = value
		}
		if peak <= 0 {
			continue
		}
		dd := (value/peak - 1) * 100
		if dd < maxDD {
			maxDD = dd
		}
	}
	return maxDD
}

func sharpeRatio(returns []float64) float64 {
	if len(returns) < 2 {
		return 0
	}
	avg := 0.0
	for _, value := range returns {
		avg += value
	}
	avg /= float64(len(returns))
	variance := 0.0
	for _, value := range returns {
		diff := value - avg
		variance += diff * diff
	}
	stdev := math.Sqrt(variance / float64(len(returns)-1))
	if stdev == 0 {
		return 0
	}
	return avg / stdev * math.Sqrt(252)
}

func sortinoRatio(returns []float64) float64 {
	if len(returns) < 2 {
		return 0
	}
	avg := 0.0
	downside := []float64{}
	for _, value := range returns {
		avg += value
		if value < 0 {
			downside = append(downside, value)
		}
	}
	avg /= float64(len(returns))
	if len(downside) == 0 {
		return 0
	}
	variance := 0.0
	for _, value := range downside {
		variance += value * value
	}
	downsideDeviation := math.Sqrt(variance / float64(len(downside)))
	if downsideDeviation == 0 {
		return 0
	}
	return avg / downsideDeviation * math.Sqrt(252)
}

func annualizedVolatilityPct(returns []float64) float64 {
	if len(returns) < 2 {
		return 0
	}
	avg := 0.0
	for _, value := range returns {
		avg += value
	}
	avg /= float64(len(returns))
	variance := 0.0
	for _, value := range returns {
		diff := value - avg
		variance += diff * diff
	}
	return math.Sqrt(variance/float64(len(returns)-1)) * math.Sqrt(252) * 100
}

func calmarRatio(cagrPct, maxDrawdownPct float64) float64 {
	if maxDrawdownPct >= 0 {
		return 0
	}
	return cagrPct / math.Abs(maxDrawdownPct)
}

func summarizeMarketData(data MarketData) MarketSummary {
	tickers := make([]string, 0, len(data.Prices))
	for ticker := range data.Prices {
		tickers = append(tickers, ticker)
	}
	sort.Strings(tickers)
	start := ""
	end := ""
	if len(data.Dates) > 0 {
		start = data.Dates[0]
		end = data.Dates[len(data.Dates)-1]
	}
	return MarketSummary{
		Source:   data.Source,
		Start:    start,
		End:      end,
		Days:     len(data.Dates),
		Tickers:  tickers,
		Periods:  DefaultBacktestPeriods(),
		Coverage: summarizeCoverage(data),
	}
}

func DefaultBacktestPeriods() []BacktestPeriod {
	return []BacktestPeriod{
		{ID: "trump-1", Name: "Trump 1기", StartDate: "2017-01-20", EndDate: "2021-01-20"},
		{ID: "biden", Name: "Biden 임기", StartDate: "2021-01-20", EndDate: "2025-01-20"},
		{ID: "combined", Name: "2017-2025 통합", StartDate: "2017-01-20", EndDate: "2025-01-20"},
	}
}

func summarizeCoverage(data MarketData) DataCoverage {
	schema := data.SchemaVersion
	if schema == "" {
		schema = "legacy"
	}
	assertions := []string{
		"국면 신호는 시뮬레이션 당일 장마감까지 알 수 있는 데이터만 사용합니다.",
		"원화 현금흐름은 납입일 또는 다음 거래일의 USD/KRW 환율로 100% 환전합니다.",
		"배당은 원천징수 후 달러 현금으로 재투자되며 연말 간이 세금 정산을 반영합니다.",
		"매수와 매도에는 Toss Securities 0.1% 거래 수수료를 반영합니다.",
		"지원 포트폴리오 자산은 QQQ, SPYG, QLD, GPIQ, JEPQ, TLT, SGOV, USD 현금으로 제한합니다.",
	}
	if len(data.OHLCV) > 0 {
		assertions = append(assertions, "OHLCV와 거래량 데이터가 수집되어 있습니다.")
	}
	if len(data.Context) > 0 {
		assertions = append(assertions, "거시 지표와 변동성 지표가 전략 캘린더에 맞춰 정렬되어 있습니다.")
	}
	if validBreadthLength(data.Breadth, len(data.Dates)) {
		assertions = append(assertions, "시장폭 입력값 advancers, decliners, upVolume, downVolume이 날짜별로 정렬되어 있습니다.")
	}
	return DataCoverage{
		SchemaVersion:     schema,
		TradingDays:       len(data.Dates),
		AssetCount:        len(data.Prices),
		PriceSeries:       len(data.Prices),
		OHLCVSeries:       countCompleteOHLCV(data.OHLCV),
		DividendSeries:    len(data.Dividends),
		SplitSeries:       len(data.Splits),
		ContextSeries:     len(data.Context),
		HasBreadth:        validBreadthLength(data.Breadth, len(data.Dates)),
		BreadthSource:     data.Breadth.Source,
		HasFX:             len(data.FXUSDKRW) == len(data.Dates) && len(data.Dates) > 0,
		ContextTickers:    sortedKeys(data.Context),
		QualityAssertions: assertions,
	}
}

func countCompleteOHLCV(input map[string]OHLCVSeries) int {
	count := 0
	for _, series := range input {
		if len(series.Open) > 0 &&
			len(series.High) > 0 &&
			len(series.Low) > 0 &&
			len(series.Close) > 0 &&
			len(series.AdjClose) > 0 &&
			len(series.Volume) > 0 {
			count++
		}
	}
	return count
}

func validateMarketData(data MarketData) error {
	if len(data.Dates) == 0 {
		return errors.New("market data has no dates")
	}
	if len(data.FXUSDKRW) != len(data.Dates) {
		return errors.New("fxUsdKrw length must match dates")
	}
	for ticker, prices := range data.Prices {
		if len(prices) != len(data.Dates) {
			return errors.New("price length mismatch for " + ticker)
		}
	}
	for ticker, dividends := range data.Dividends {
		if len(dividends) != len(data.Dates) {
			return errors.New("dividend length mismatch for " + ticker)
		}
	}
	for ticker, splits := range data.Splits {
		if len(splits) != len(data.Dates) {
			return errors.New("split length mismatch for " + ticker)
		}
	}
	for ticker, series := range data.OHLCV {
		if !validOHLCVLength(series, len(data.Dates)) {
			return errors.New("ohlcv length mismatch for " + ticker)
		}
	}
	for ticker, series := range data.Context {
		if len(series) != len(data.Dates) {
			return errors.New("context length mismatch for " + ticker)
		}
	}
	if hasAnyBreadth(data.Breadth) && !validBreadthLength(data.Breadth, len(data.Dates)) {
		return errors.New("breadth length mismatch")
	}
	return nil
}

func validOHLCVLength(series OHLCVSeries, dates int) bool {
	return len(series.Open) == dates &&
		len(series.High) == dates &&
		len(series.Low) == dates &&
		len(series.Close) == dates &&
		len(series.AdjClose) == dates &&
		len(series.Volume) == dates
}

func hasAnyBreadth(series BreadthSeries) bool {
	return len(series.Advancers) > 0 ||
		len(series.Decliners) > 0 ||
		len(series.UpVolume) > 0 ||
		len(series.DownVolume) > 0
}

func validBreadthLength(series BreadthSeries, dates int) bool {
	return len(series.Advancers) == dates &&
		len(series.Decliners) == dates &&
		len(series.UpVolume) == dates &&
		len(series.DownVolume) == dates
}

func validateStrategy(data MarketData, strategy StrategyConfig) error {
	if strategy.ID == "" {
		return errors.New("strategy id is required")
	}
	return validateStrategyConfig(data, strategy)
}

func validateStrategyConfig(data MarketData, strategy StrategyConfig) error {
	if strategy.Rule.ReferenceTicker == "" && len(strategy.Rule.BullConditions) == 0 && len(strategy.Rule.BearConditions) == 0 {
		return errors.New("strategy rule referenceTicker is required")
	}
	if strategy.Rule.ReferenceTicker != "" {
		if _, ok := data.Prices[strategy.Rule.ReferenceTicker]; !ok {
			return errors.New("reference ticker missing from market data: " + strategy.Rule.ReferenceTicker)
		}
	}
	for _, condition := range append(strategy.Rule.BullConditions, strategy.Rule.BearConditions...) {
		if condition.Ticker == "" {
			return errors.New("condition ticker is required")
		}
		if len(signalSeries(data, condition)) == 0 {
			return errors.New("condition ticker missing from market data: " + condition.Ticker)
		}
	}
	for _, asset := range strategy.Assets {
		if asset.Ticker == CashTicker {
			continue
		}
		if !requiredPortfolioAssetSet[asset.Ticker] {
			return errors.New("unsupported portfolio asset: " + asset.Ticker)
		}
		if _, ok := data.Prices[asset.Ticker]; !ok {
			return errors.New("asset ticker missing from market data: " + asset.Ticker)
		}
	}
	if err := validateAssetGroupSelections(strategy.Assets); err != nil {
		return err
	}
	if len(strategy.PortfolioTargets) == 0 {
		return errors.New("strategy portfolioTargets are required")
	}
	return nil
}

func validateAssetGroupSelections(assets []AssetConfig) error {
	groupCounts := map[string]int{}
	for _, asset := range assets {
		group := assetGroupForTicker(asset.Ticker)
		if group == "" || group == "cash" {
			continue
		}
		groupCounts[group]++
		if groupCounts[group] > 1 {
			return errors.New("strategy selects more than one ETF from asset group: " + group)
		}
	}
	return nil
}

func assetGroupForTicker(ticker string) string {
	for group, tickers := range assetGroups {
		for _, candidate := range tickers {
			if candidate == ticker {
				return group
			}
		}
	}
	return ""
}
func clampInterval(value int) int {
	if value <= 0 {
		return 1
	}
	return value
}

func clamp(value, minValue, maxValue float64) float64 {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func yearsBetween(startText, endText string) float64 {
	start, err := time.Parse("2006-01-02", startText)
	if err != nil {
		return 0
	}
	end, err := time.Parse("2006-01-02", endText)
	if err != nil {
		return 0
	}
	return end.Sub(start).Hours() / 24 / 365.25
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}

func round0(value float64) float64 {
	return math.Round(value)
}

func round4(value float64) float64 {
	return math.Round(value*10000) / 10000
}

func timeFromDateText(dateText string) time.Time {
	date, _ := time.Parse("2006-01-02", dateText)
	return date
}
