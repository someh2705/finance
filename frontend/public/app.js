const CASH_TICKER = "USD_CASH";
const CLASSIFIER_MODE = "market_regime_classifier";
const BUY_HOLD_MODE = "buy_hold";
const CONDITION_BUILDER_MODE = "condition_builder";
const WORKSPACE_STORAGE_KEY = "finance.krwRegimeWorkspace.v1";
const REQUIRED_ASSETS = ["QQQ", "SPYG", "QLD", "GPIQ", "JEPQ", "TLT", "SGOV"];

const REGIMES = [
  { key: "strong_bull", label: "강한 상승", short: "강상" },
  { key: "bull", label: "상승", short: "상승" },
  { key: "sideways", label: "횡보", short: "횡보" },
  { key: "bear", label: "하락", short: "하락" },
  { key: "strong_bear", label: "강한 하락", short: "강하" },
];
const SIMPLE_REGIMES = ["bull", "sideways", "bear"];
const CLASSIFIER_REGIMES = REGIMES.map((item) => item.key);
const TRANSITION_PAIRS = [
  ["strong_bull", "bull"],
  ["bull", "sideways"],
  ["sideways", "bear"],
  ["bear", "strong_bear"],
  ["strong_bear", "bear"],
  ["bear", "sideways"],
  ["sideways", "bull"],
  ["bull", "strong_bull"],
];

const regimeColors = {
  strong_bull: "#197a55",
  bull: "#4d8a38",
  sideways: "#996d16",
  bear: "#bd6a35",
  strong_bear: "#bd4b47",
};

const assetMeta = {
  QQQ: ["나스닥 100 ETF", "index"],
  QLD: ["나스닥 100 2배 ETF", "risk_asset"],
  SPYG: ["S&P 500 성장주 ETF", "index"],
  GPIQ: ["나스닥 커버드콜 인컴 ETF", "covered_call"],
  JEPQ: ["나스닥 커버드콜 ETF", "covered_call"],
  TLT: ["미국 장기채 ETF", "bond"],
  SGOV: ["초단기 미국채 ETF", "bond"],
};

const kindLabels = {
  index: "지수",
  covered_call: "인컴",
  bond: "채권",
  risk_asset: "위험",
  cash: "현금",
};

const ruleLabels = {
  [BUY_HOLD_MODE]: "Buy & Hold",
  [CLASSIFIER_MODE]: "시장 분류기",
  [CONDITION_BUILDER_MODE]: "조건 빌더",
  ma_deviation: "이동평균 괴리",
  lookback_return: "기간 수익률",
};

const signalIndicatorLabels = {
  lookback_return: "기간 수익률",
  ma_deviation: "이동평균 괴리",
  price_above_ma: "가격/이평",
  drawdown: "고점 대비 하락",
  volatility: "변동성",
  rsi: "RSI",
  context_level: "지표 레벨",
  context_change: "지표 변화",
};

const comparatorLabels = { gt: ">", gte: ">=", lt: "<", lte: "<=" };

const changePolicyLabels = {
  restart: "새 목표로 전환",
  finish: "진행 후 전환",
  cancel_to_cash: "현금화 후 전환",
};

const state = {
  strategies: [],
  results: [],
  arena: [],
  defaultStrategies: [],
  exampleStrategies: [],
  marketSummary: null,
  selectedId: null,
  dateRange: { start: "", end: "" },
  chartRange: null,
  drag: null,
  arenaSort: { key: "rank", dir: "asc" },
  orderSheet: null,
  builder: null,
  builderMode: "new",
  builderTransitionDuration: 10,
  builderClassifierTab: "terms",
  palette: ["#197a55", "#346da8", "#996d16", "#bd4b47", "#6f5aa7", "#5f7f3b"],
};

const els = {
  backendStatus: document.querySelector("#backend-status"),
  dataSource: document.querySelector("#data-source"),
  strategyCount: document.querySelector("#strategy-count"),
  strategyList: document.querySelector("#strategy-list"),
  kpiRow: document.querySelector("#kpi-row"),
  chart: document.querySelector("#equity-chart"),
  chartLegend: document.querySelector("#chart-legend"),
  plainStrategyName: document.querySelector("#plain-strategy-name"),
  plainRegime: document.querySelector("#plain-regime"),
  plainNextAction: document.querySelector("#plain-next-action"),
  selectedName: document.querySelector("#selected-name"),
  selectedDescription: document.querySelector("#selected-description"),
  selectedAssets: document.querySelector("#selected-assets"),
  allocationList: document.querySelector("#allocation-list"),
  regimeStrip: document.querySelector("#regime-strip"),
  formulaSummary: document.querySelector("#formula-summary"),
  formulaGroups: document.querySelector("#formula-groups"),
  visiblePeriod: document.querySelector("#visible-period"),
  startDateInput: document.querySelector("#start-date-input"),
  endDateInput: document.querySelector("#end-date-input"),
  range1y: document.querySelector("#range-1y"),
  range3y: document.querySelector("#range-3y"),
  periodTrump: document.querySelector("#period-trump"),
  periodBiden: document.querySelector("#period-biden"),
  periodCombined: document.querySelector("#period-combined"),
  rangeAll: document.querySelector("#range-all"),
  zoomOutButton: document.querySelector("#zoom-out-button"),
  compareToggle: document.querySelector("#compare-toggle"),
  runButton: document.querySelector("#run-button"),
  refreshButton: document.querySelector("#refresh-button"),
  restoreDefaultsButton: document.querySelector("#restore-defaults-button"),
  resetWorkspaceButton: document.querySelector("#reset-workspace-button"),
  arenaButton: document.querySelector("#arena-button"),
  addStrategyButton: document.querySelector("#add-strategy-button"),
  editStrategyButton: document.querySelector("#edit-strategy-button"),
  cloneStrategyButton: document.querySelector("#clone-strategy-button"),
  deleteStrategyButton: document.querySelector("#delete-strategy-button"),
  arenaTable: document.querySelector("#arena-table"),
  arenaSummary: document.querySelector("#arena-summary"),
  arenaBenchmarkList: document.querySelector("#arena-benchmark-list"),
  arenaUniverseSelect: document.querySelector("#arena-universe-select"),
  arenaAssetSelect: document.querySelector("#arena-asset-select"),
  arenaMaxCandidates: document.querySelector("#arena-max-candidates"),
  arenaAllowCash: document.querySelector("#arena-allow-cash"),
  orderButton: document.querySelector("#order-button"),
  orderCashUsd: document.querySelector("#order-cash-usd"),
  orderDays: document.querySelector("#order-days"),
  orderYtdPl: document.querySelector("#order-ytd-pl"),
  orderYtdDividends: document.querySelector("#order-ytd-dividends"),
  orderYtdFees: document.querySelector("#order-ytd-fees"),
  holdingInputs: document.querySelector("#holding-inputs"),
  orderSummary: document.querySelector("#order-summary"),
  orderTable: document.querySelector("#order-table"),
  initialInput: document.querySelector("#initial-input"),
  salaryInput: document.querySelector("#salary-input"),
  ruleModeSelect: document.querySelector("#rule-mode-select"),
  referenceSelect: document.querySelector("#reference-select"),
  lookbackInput: document.querySelector("#lookback-input"),
  lookbackLabel: document.querySelector("#lookback-label"),
  simpleRuleControls: document.querySelector("#simple-rule-controls"),
  bullInput: document.querySelector("#bull-input"),
  bullLabel: document.querySelector("#bull-label"),
  bearInput: document.querySelector("#bear-input"),
  bearLabel: document.querySelector("#bear-label"),
  rebalanceIntervalInput: document.querySelector("#rebalance-interval-input"),
  changePolicySelect: document.querySelector("#change-policy-select"),
  rebalanceStepInput: document.querySelector("#rebalance-step-input"),
  rebalanceStepLabel: document.querySelector("#rebalance-step-label"),
  taxInput: document.querySelector("#tax-input"),
  taxLabel: document.querySelector("#tax-label"),
  strategyModal: document.querySelector("#strategy-modal"),
  strategyModalTitle: document.querySelector("#strategy-modal-title"),
  closeStrategyModal: document.querySelector("#close-strategy-modal"),
  saveStrategyButton: document.querySelector("#save-strategy-button"),
  strategyError: document.querySelector("#strategy-error"),
  builderName: document.querySelector("#builder-name"),
  builderRuleMode: document.querySelector("#builder-rule-mode"),
  builderReference: document.querySelector("#builder-reference"),
  builderBull: document.querySelector("#builder-bull"),
  builderBear: document.querySelector("#builder-bear"),
  builderLookback: document.querySelector("#builder-lookback"),
  builderTransitionDuration: document.querySelector("#builder-transition-duration"),
  applyTransitionDuration: document.querySelector("#apply-transition-duration"),
  builderAssetSelect: document.querySelector("#builder-asset-select"),
  exampleTemplateSelect: document.querySelector("#example-template-select"),
  addAssetRow: document.querySelector("#add-asset-row"),
  assetBuilder: document.querySelector("#asset-builder"),
  allocationMatrix: document.querySelector("#allocation-matrix"),
  conditionBuilderSection: document.querySelector("#condition-builder-section"),
  conditionBuilder: document.querySelector("#condition-builder"),
  classifierEditorSection: document.querySelector("#classifier-editor-section"),
  classifierPreview: document.querySelector("#classifier-preview"),
  classifierEditor: document.querySelector("#classifier-editor"),
  transitionBuilderSection: document.querySelector("#transition-builder-section"),
  transitionBuilder: document.querySelector("#transition-builder"),
  builderInitialUsd: document.querySelector("#builder-initial-usd"),
  builderMonthlySalary: document.querySelector("#builder-monthly-salary"),
  builderDepositDay: document.querySelector("#builder-deposit-day"),
  builderTaxRate: document.querySelector("#builder-tax-rate"),
  annualBonusButton: document.querySelector("#annual-bonus-button"),
  addRecurringBonusRow: document.querySelector("#add-recurring-bonus-row"),
  recurringBonusBuilder: document.querySelector("#recurring-bonus-builder"),
  addBonusRow: document.querySelector("#add-bonus-row"),
  bonusBuilder: document.querySelector("#bonus-builder"),
  builderRebalanceSection: document.querySelector("#builder-rebalance-section"),
  builderRebalanceInterval: document.querySelector("#builder-rebalance-interval"),
  builderChangePolicy: document.querySelector("#builder-change-policy"),
  builderRebalanceStep: document.querySelector("#builder-rebalance-step"),
  builderStepLabel: document.querySelector("#builder-step-label"),
};

window.addEventListener("resize", () => drawChart());
els.refreshButton.addEventListener("click", loadDemo);
els.restoreDefaultsButton.addEventListener("click", restoreDefaultBenchmarks);
els.resetWorkspaceButton.addEventListener("click", resetWorkspaceToDefaults);
els.runButton.addEventListener("click", runBacktest);
els.range1y.addEventListener("click", () => setPresetRange(365));
els.range3y.addEventListener("click", () => setPresetRange(365 * 3));
els.periodTrump.addEventListener("click", () => setNamedPeriod("trump-1"));
els.periodBiden.addEventListener("click", () => setNamedPeriod("biden"));
els.periodCombined.addEventListener("click", () => setNamedPeriod("combined"));
els.rangeAll.addEventListener("click", setAllRange);
els.startDateInput.addEventListener("change", () => setDateRangeFromInputs(true));
els.endDateInput.addEventListener("change", () => setDateRangeFromInputs(true));
els.zoomOutButton.addEventListener("click", () => zoomChart(1.8));
els.compareToggle.addEventListener("change", () => drawChart());
els.addStrategyButton.addEventListener("click", () => openStrategyModal("blank"));
els.editStrategyButton.addEventListener("click", () => openStrategyModal("edit"));
els.cloneStrategyButton.addEventListener("click", () => openStrategyModal("clone"));
els.deleteStrategyButton.addEventListener("click", () => deleteStrategy(state.selectedId));
els.closeStrategyModal.addEventListener("click", closeStrategyModal);
els.saveStrategyButton.addEventListener("click", saveStrategyFromBuilder);
els.strategyModal.addEventListener("click", handleModalClick);
els.strategyModal.addEventListener("input", handleBuilderInput);
els.strategyModal.addEventListener("change", handleBuilderChange);
els.strategyList.addEventListener("click", handleStrategyListClick);
els.arenaTable.addEventListener("click", handleArenaTableClick);
els.chart.addEventListener("wheel", handleChartWheel, { passive: false });
els.chart.addEventListener("pointerdown", handleChartPointerDown);
els.chart.addEventListener("pointermove", handleChartPointerMove);
els.chart.addEventListener("pointerup", handleChartPointerUp);
els.chart.addEventListener("pointerleave", handleChartPointerUp);
els.arenaUniverseSelect.addEventListener("change", renderArenaControls);
els.orderButton.addEventListener("click", runOrderSheet);
els.holdingInputs.addEventListener("input", () => {
  state.orderSheet = null;
  renderOrderSheet();
});
els.exampleTemplateSelect.addEventListener("change", () => {
  if (!els.exampleTemplateSelect.value) return;
  openStrategyModal(els.exampleTemplateSelect.value);
  els.exampleTemplateSelect.value = "";
});

document.querySelectorAll("[data-arena-sort]").forEach((button) => {
  button.addEventListener("click", () => sortArena(button.dataset.arenaSort));
});
document.querySelectorAll("[data-template]").forEach((button) => {
  button.addEventListener("click", () => openStrategyModal(button.dataset.template));
});
document.querySelectorAll("[data-classifier-tab]").forEach((button) => {
  button.addEventListener("click", () => {
    state.builderClassifierTab = button.dataset.classifierTab;
    renderClassifierEditor();
  });
});
[
  els.initialInput,
  els.salaryInput,
  els.ruleModeSelect,
  els.referenceSelect,
  els.lookbackInput,
  els.bullInput,
  els.bearInput,
  els.rebalanceIntervalInput,
  els.changePolicySelect,
  els.rebalanceStepInput,
  els.taxInput,
].forEach((input) => input.addEventListener("input", handleInspectorInput));

loadDemo();

async function loadDemo() {
  setBusy(true);
  try {
    const data = await api("/api/demo");
    const serverStrategies = (data.strategies || []).map(normalizeStrategyForUI);
    state.defaultStrategies = serverStrategies.filter((strategy) => strategy.metadata?.role === "benchmark");
    state.exampleStrategies = serverStrategies.filter((strategy) => strategy.metadata?.role !== "benchmark");
    state.marketSummary = data.backtest.marketSummary;
    initializeDateRange();
    els.backendStatus.textContent = "정상";
    els.backendStatus.className = "positive";
    const saved = loadWorkspace();
    if (saved?.strategies?.length || saved?.strategies?.length === 0) {
      state.strategies = saved.strategies.map(normalizeStrategyForUI);
      state.selectedId = saved.selectedId || state.strategies[0]?.id || null;
      state.arena = [];
      await postBacktest(state.strategies, { persist: false });
    } else {
      state.strategies = state.defaultStrategies.map((strategy) => deepClone(strategy));
      state.results = (data.backtest.results || []).filter((result) => state.strategies.some((strategy) => strategy.id === result.strategyId));
      state.arena = data.arena.results || [];
      state.selectedId = selectedResult()?.strategyId || state.strategies[0]?.id || null;
      persistWorkspace();
      resetChartRange();
      renderAll();
    }
  } catch (error) {
    els.backendStatus.textContent = "오프라인";
    els.backendStatus.className = "negative";
    els.dataSource.textContent = "Go 백엔드를 8080 포트에서 실행하세요";
    console.error(error);
  } finally {
    setBusy(false);
  }
}

async function runBacktest() {
  commitInspectorChanges();
  await postBacktest(state.strategies);
}

async function postBacktest(strategies, options = {}) {
  setBusy(true);
  try {
    if (!strategies.length) {
      state.strategies = [];
      state.results = [];
      state.arena = [];
      state.selectedId = null;
      if (options.persist !== false) persistWorkspace();
      resetChartRange();
      renderAll();
      return;
    }
    const data = await api("/api/backtest", {
      method: "POST",
      body: JSON.stringify({ strategies, ...requestDateRange() }),
    });
    state.strategies = strategies.map(normalizeStrategyForUI);
    state.results = data.results || [];
    state.marketSummary = data.marketSummary;
    if (!state.results.some((result) => result.strategyId === state.selectedId)) {
      state.selectedId = state.results[0]?.strategyId || state.strategies[0]?.id || null;
    }
    if (options.persist !== false) persistWorkspace();
    resetChartRange();
    renderAll();
  } catch (error) {
    window.alert(error.message || "계산에 실패했습니다.");
    console.error(error);
  } finally {
    setBusy(false);
  }
}

async function runArena() {
  setBusy(true);
  try {
    commitInspectorChanges();
    const selected = selectedStrategy();
    const benchmarkIds = selectedArenaBenchmarkIds();
    if (!selected || !benchmarkIds.length) {
      els.arenaSummary.textContent = "기준 전략 선택 필요";
      return;
    }
    const data = await api("/api/arena", {
      method: "POST",
      body: JSON.stringify({
        baseStrategy: deepClone(selected),
        objective: "beat_return_and_drawdown",
        searchUniverse: "loaded_etfs_all",
        benchmarkStrategyIds: benchmarkIds,
        allowedAssetTickers: arenaAllowedAssetTickers(),
        candidateAssetCounts: checkedNumbers("[data-arena-asset-count]", [1, 2, 3, 4]),
        transitionDurations: checkedNumbers("[data-arena-duration]", [5, 10, 21, 42, 63]),
        mddLimitsPct: checkedNumbers("[data-arena-mdd-limit]", [10, 15, 20, 25, 30]),
        allowCash: els.arenaAllowCash.checked,
        maxDrawdownMustBeat: true,
        maxCandidates: Number(els.arenaMaxCandidates.value || 15000),
        maxResults: 12,
        ...requestDateRange(),
      }),
    });
    state.arena = data.results || [];
    renderArena();
  } catch (error) {
    window.alert(error.message || "후보 계산에 실패했습니다.");
    console.error(error);
  } finally {
    setBusy(false);
  }
}

async function api(path, options = {}) {
  const response = await fetch(path, {
    headers: { "Content-Type": "application/json", ...(options.headers || {}) },
    ...options,
  });
  if (!response.ok) {
    throw new Error(await response.text());
  }
  return response.json();
}

function renderAll() {
  renderDataSource();
  renderVisiblePeriod();
  renderStrategies();
  renderExampleTemplates();
  renderArenaControls();
  renderPlainSummary();
  renderKpis();
  renderInspector();
  renderArena();
  renderHoldingInputs();
  renderOrderSheet();
  drawChart();
}

function initializeDateRange() {
  if (!state.marketSummary) return;
  if (!state.dateRange.start) state.dateRange.start = state.marketSummary.start;
  if (!state.dateRange.end) state.dateRange.end = state.marketSummary.end;
  els.startDateInput.value = state.dateRange.start;
  els.endDateInput.value = state.dateRange.end;
}

function requestDateRange() {
  return {
    startDate: state.dateRange.start || "",
    endDate: state.dateRange.end || "",
  };
}

function setDateRangeFromInputs(run) {
  state.dateRange.start = els.startDateInput.value;
  state.dateRange.end = els.endDateInput.value;
  if (run) runBacktest();
}

function setPresetRange(days) {
  const end = parseDate(state.dateRange.end || state.marketSummary?.end);
  if (!end) return;
  const start = new Date(end);
  start.setDate(start.getDate() - days);
  state.dateRange.start = formatDate(start);
  state.dateRange.end = formatDate(end);
  els.startDateInput.value = state.dateRange.start;
  els.endDateInput.value = state.dateRange.end;
  runBacktest();
}

function setNamedPeriod(id) {
  const period = (state.marketSummary?.periods || []).find((item) => item.id === id);
  if (!period) return;
  state.dateRange.start = period.startDate;
  state.dateRange.end = period.endDate;
  els.startDateInput.value = state.dateRange.start;
  els.endDateInput.value = state.dateRange.end;
  runBacktest();
}

function setAllRange() {
  if (!state.marketSummary) return;
  state.dateRange.start = state.marketSummary.start;
  state.dateRange.end = state.marketSummary.end;
  els.startDateInput.value = state.dateRange.start;
  els.endDateInput.value = state.dateRange.end;
  runBacktest();
}

function renderDataSource() {
  const summary = state.marketSummary;
  els.strategyCount.textContent = `${state.strategies.length}개`;
  if (!summary) {
    els.dataSource.textContent = "확인 중";
    return;
  }
  const source = summary.source || "";
  const mode = source.includes("deterministic") ? "데모 데이터" : "시장 데이터";
  els.dataSource.textContent = `${mode} · ${summary.days}일 · ${REQUIRED_ASSETS.length}자산`;
}

function renderVisiblePeriod() {
  const selected = selectedResult();
  const series = selected?.series || [];
  const start = series[0]?.date || state.marketSummary?.start || "-";
  const end = series.at(-1)?.date || state.marketSummary?.end || "-";
  els.visiblePeriod.textContent = `${start} - ${end}`;
}

function renderStrategies() {
  if (!state.strategies.length) {
    els.strategyList.innerHTML = `<div class="empty-state">전략이 없습니다. 기본 전략을 복원하거나 새 전략을 만드세요.</div>`;
    return;
  }
  const resultById = new Map(state.results.map((result) => [result.strategyId, result]));
  const rows = [...state.strategies]
    .sort((a, b) => {
      const aBenchmark = a.metadata?.role === "benchmark" ? 0 : 1;
      const bBenchmark = b.metadata?.role === "benchmark" ? 0 : 1;
      if (aBenchmark !== bBenchmark) return aBenchmark - bBenchmark;
      return state.strategies.indexOf(a) - state.strategies.indexOf(b);
    })
    .map((strategy) => resultById.get(strategy.id) || { strategyId: strategy.id, strategyName: strategy.name });
  els.strategyList.innerHTML = rows
    .map((result, index) => {
      const active = result.strategyId === state.selectedId ? " active" : "";
      const color = state.palette[index % state.palette.length];
      const resultLine = Number.isFinite(result.afterTaxFinalValueKrw || result.finalValueKrw)
        ? `${compactMoney(result.afterTaxFinalValueKrw || result.finalValueKrw)} · ${signed(result.totalReturnPct)}`
        : ruleLabels[selectedStrategyById(result.strategyId)?.rule?.mode] || "전략";
      return `
        <div class="strategy-row${active}" style="--color:${color}">
          <button class="strategy-button" data-strategy-id="${escapeHtml(result.strategyId)}" type="button">
            <strong>${escapeHtml(result.strategyName)}</strong>
            <span>${escapeHtml(resultLine)}</span>
          </button>
          <button class="ghost-button icon-button" data-delete-strategy="${escapeHtml(result.strategyId)}" type="button" aria-label="전략 삭제">X</button>
        </div>
      `;
    })
    .join("");
}

function renderExampleTemplates() {
  if (!els.exampleTemplateSelect) return;
  const currentValue = els.exampleTemplateSelect.value;
  els.exampleTemplateSelect.innerHTML = `
    <option value="">예시 전략 불러오기</option>
    ${state.exampleStrategies
      .map((strategy) => `<option value="${escapeHtml(strategy.id)}">${escapeHtml(strategy.name)}</option>`)
      .join("")}
  `;
  els.exampleTemplateSelect.value = currentValue && state.exampleStrategies.some((strategy) => strategy.id === currentValue) ? currentValue : "";
}

function renderArenaControls() {
  const selectedBenchmarks = new Set([...els.arenaBenchmarkList.querySelectorAll("[data-arena-benchmark]")].filter((input) => input.checked).map((input) => input.value));
  const benchmarkStrategies = state.strategies.filter((strategy) => strategy.metadata?.role === "benchmark");
  els.arenaBenchmarkList.innerHTML = `<legend>기준 전략</legend>${
    benchmarkStrategies
      .map((strategy) => {
        const checked = selectedBenchmarks.size ? selectedBenchmarks.has(strategy.id) : true;
        return `<label><input data-arena-benchmark type="checkbox" value="${escapeHtml(strategy.id)}" ${checked ? "checked" : ""} />${escapeHtml(strategy.name)}</label>`;
      })
      .join("") || `<span class="arena-summary">기준 전략 없음</span>`
  }`;
  const selectedAssets = new Set([...els.arenaAssetSelect.selectedOptions].map((option) => option.value));
  els.arenaAssetSelect.innerHTML = assetUniverse()
    .map((ticker) => `<option value="${escapeHtml(ticker)}" ${selectedAssets.has(ticker) ? "selected" : ""}>${escapeHtml(ticker)} · ${escapeHtml(assetName(ticker))}</option>`)
    .join("");
  els.arenaAssetSelect.disabled = els.arenaUniverseSelect.value !== "custom";
  const hasBenchmarks = selectedArenaBenchmarkIds().length > 0;
  els.arenaButton.disabled = !hasBenchmarks || !state.strategies.length;
  if (!hasBenchmarks) els.arenaSummary.textContent = "기준 전략 선택 필요";
}

function renderPlainSummary() {
  const selected = selectedResult();
  if (!selected) {
    els.plainStrategyName.textContent = "-";
    els.plainRegime.textContent = "-";
    els.plainNextAction.textContent = "전략 없음";
    return;
  }
  const latest = selected.series?.at(-1);
  const best = [...state.results].sort((a, b) => (b.afterTaxFinalValueKrw || b.finalValueKrw || 0) - (a.afterTaxFinalValueKrw || a.finalValueKrw || 0))[0];
  els.plainStrategyName.textContent = selected.strategyName;
  els.plainRegime.textContent = latest ? regimeLabel(latest.regime) : "-";
  if (best?.strategyId && best.strategyId !== selected.strategyId) {
    els.plainNextAction.textContent = `${best.strategyName} 1위`;
  } else {
    els.plainNextAction.textContent = "현재 선택 전략";
  }
}

function renderKpis() {
  const selected = selectedResult();
  if (!selected) {
    els.kpiRow.innerHTML = "";
    return;
  }
  const rows = [
    ["세후 원화", money(selected.afterTaxFinalValueKrw || selected.finalValueKrw), `투입 ${money(selected.investedKrw)}`],
    ["총수익", signed(selected.totalReturnPct), `CAGR ${signed(selected.cagrPct)}`],
    ["원화 MDD", signed(selected.maxDrawdownPct), `변동성 ${number(selected.annualVolPct)}%`],
    ["세금/수수료", money(selected.taxesKrw), `${money(selected.feesKrw)} · 거래 ${selected.trades}회`],
  ];
  els.kpiRow.innerHTML = rows
    .map(
      ([label, value, note]) => `
        <div class="metric">
          <span>${label}</span>
          <strong class="${classForValue(value)}">${value}</strong>
          <em>${note}</em>
        </div>
      `
    )
    .join("");
}

function renderInspector() {
  const strategy = selectedStrategy();
  const hasStrategy = Boolean(strategy);
  els.editStrategyButton.disabled = !hasStrategy;
  els.cloneStrategyButton.disabled = !hasStrategy;
  els.deleteStrategyButton.disabled = !hasStrategy;
  [
    els.initialInput,
    els.salaryInput,
    els.ruleModeSelect,
    els.referenceSelect,
    els.lookbackInput,
    els.bullInput,
    els.bearInput,
    els.rebalanceIntervalInput,
    els.changePolicySelect,
    els.rebalanceStepInput,
    els.taxInput,
  ].forEach((input) => {
    input.disabled = !hasStrategy;
  });
  if (!strategy) {
    els.selectedName.textContent = "전략 없음";
    els.selectedDescription.textContent = "전략을 만들거나 기본 전략을 복원하세요.";
    els.selectedAssets.innerHTML = "";
    els.allocationList.innerHTML = "";
    els.regimeStrip.innerHTML = "";
    renderFormulaPanel(null);
    return;
  }
  const result = selectedResult();
  els.selectedName.textContent = strategy.name || "-";
  els.selectedDescription.textContent = strategy.description || describeStrategy(strategy);
  els.selectedAssets.innerHTML = strategy.assets
    .map((asset) => `<span class="asset-chip">${escapeHtml(asset.ticker)} · ${escapeHtml(kindLabel(asset.kind))}</span>`)
    .join("");

  populateTickerSelect(els.referenceSelect, strategy.rule?.referenceTicker || strategy.assets[0]?.ticker || "QQQ");
  els.initialInput.value = numberOr(strategy.initialKrw, 30000000);
  els.salaryInput.value = numberOr(strategy.cashflow?.monthlySalaryKrw, 0);
  els.ruleModeSelect.value = strategy.rule?.mode || "ma_deviation";
  els.lookbackInput.value = numberOr(strategy.rule?.lookbackDays, 60);
  els.bullInput.value = numberOr(strategy.rule?.bullThresholdPct, 3);
  els.bearInput.value = numberOr(strategy.rule?.bearThresholdPct, -6);
  els.rebalanceIntervalInput.value = String(numberOr(strategy.rebalanceIntervalDays, 21));
  els.changePolicySelect.value = strategy.onRegimeChangeDuringRebalance || "restart";
  els.rebalanceStepInput.value = numberOr(strategy.rebalanceStepPct, 1);
  els.taxInput.value = numberOr(strategy.dividendTaxRate, 0.15);
  syncInspectorLabels();
  renderAllocation(result);
  renderRegimeStrip(result);
  renderFormulaPanel(result);
}

function renderAllocation(selected) {
  const entries = Object.entries(selected?.allocation || {})
    .filter(([, weight]) => weight > 0.0001)
    .sort((a, b) => b[1] - a[1]);
  if (!entries.length) {
    els.allocationList.innerHTML = `<span class="arena-summary">계산 후 표시됩니다.</span>`;
    return;
  }
  els.allocationList.innerHTML = entries
    .map(([ticker, weight], index) => {
      const color = state.palette[index % state.palette.length];
      return `
        <div class="allocation-row">
          <strong>${escapeHtml(ticker)}</strong>
          <div class="allocation-bar"><span style="--width:${Math.round(weight * 100)}%;--color:${color}"></span></div>
          <span>${Math.round(weight * 100)}%</span>
        </div>
      `;
    })
    .join("");
}

function renderRegimeStrip(selected) {
  const days = selected?.regimeDays || {};
  const total = Object.values(days).reduce((sum, value) => sum + Number(value || 0), 0);
  els.regimeStrip.innerHTML = REGIMES.map((regime) => {
    const dayCount = days[regime.key] || 0;
    const pct = total ? Math.round((dayCount / total) * 100) : 0;
    return `
      <div class="regime-cell">
        <span>${regime.short}</span>
        <strong style="--color:${regimeColors[regime.key]}">${pct}%</strong>
      </div>
    `;
  }).join("");
}

function renderFormulaPanel(selected) {
  const latest = selected?.series?.at(-1);
  const inputs = latest?.regimeInputs;
  if (!els.formulaSummary || !els.formulaGroups) return;
  if (!latest || !inputs) {
    els.formulaSummary.innerHTML = `<span class="arena-summary">시장 분류기 전략을 계산하면 표시됩니다.</span>`;
    els.formulaGroups.innerHTML = "";
    return;
  }
  const source = inputs.breadthSource === "derived_from_loaded_etfs" ? "ETF proxy 기반" : inputs.breadthSource || "확인 중";
  els.formulaSummary.innerHTML = `
    <div>
      <span>최신 날짜</span>
      <strong>${escapeHtml(latest.date)}</strong>
    </div>
    <div>
      <span>market_score</span>
      <strong>${number(latest.marketScore)}</strong>
    </div>
    <div>
      <span>최종 국면</span>
      <strong>${escapeHtml(regimeLabel(inputs.finalRegime || latest.regime))}</strong>
    </div>
    <div>
      <span>강제 보정</span>
      <strong>${escapeHtml(adjustmentLabel(inputs.adjustment))}</strong>
    </div>
    <div>
      <span>시장폭</span>
      <strong>${escapeHtml(source)}</strong>
    </div>
  `;
  const groups = [
    ["SPY", [["spy_ret", ratioPct(inputs.spyRet)], ["intraday", ratioPct(inputs.spyIntraday)], ["range_pos", ratioValue(inputs.spyRangePos)]]],
    ["상대강도", [["RSP-SPY", ratioPct(inputs.rspSpy)], ["QQQ-SPY", ratioPct(inputs.qqqSpy)], ["IWM-SPY", ratioPct(inputs.iwmSpy)]]],
    ["VIX/크레딧", [["vix_ret", ratioPct(inputs.vixRet)], ["vix_z", number(inputs.vixZ)], ["credit", ratioPct(inputs.creditRet)]]],
    ["시장폭/거래량", [["adv", ratioValue(inputs.advRatio)], ["upvol", ratioValue(inputs.upVolRatio)], ["rel_vol", number(inputs.relVol)]]],
    ["추세/밴드", [["ma20_gap", ratioPct(inputs.ma20Gap)], ["ma20_slope", ratioPct(inputs.ma20Slope)], ["bb_pos", ratioValue(inputs.bbPos)]]],
    ["섹터", [["sector_up", ratioValue(inputs.sectorUpRatio)], ["cyc-def", ratioPct(inputs.cycDef)]]],
  ];
  els.formulaGroups.innerHTML = groups
    .map(
      ([title, rows]) => `
        <div class="formula-group">
          <strong>${escapeHtml(title)}</strong>
          ${rows.map(([label, value]) => `<span><em>${escapeHtml(label)}</em>${escapeHtml(value)}</span>`).join("")}
        </div>
      `
    )
    .join("");
}

function renderArena() {
  const rows = sortedArenaRows();
  if (!rows.length) {
    els.arenaSummary.textContent = "후보 계산 결과가 없습니다.";
    els.arenaTable.innerHTML = "";
    return;
  }
  const best = rows[0];
  const passed = rows.filter((row) => row.beatsBenchmarks).length;
  const summaryPrefix = passed ? `${passed}개 후보 통과` : "통과 후보 없음 · 가장 근접한 후보";
  els.arenaSummary.innerHTML = `<strong>${summaryPrefix}</strong> · ${escapeHtml(best.strategyName)} · ${money(best.afterTaxFinalValueKrw || best.finalValueKrw)} · 기준 ${moneyGap(best.benchmarkFinalValueGapKrw)}`;
  els.arenaTable.innerHTML = rows
    .map(
      (row, index) => `
        <tr>
          <td>${passBadge(row)}<br /><span class="arena-summary">#${row.rank || index + 1}</span></td>
          <td>${number(row.mddLimitPct)}%</td>
          <td>${money(row.afterTaxFinalValueKrw || row.finalValueKrw)}</td>
          <td class="${row.benchmarkFinalValueGapKrw >= 0 ? "positive" : "negative"}">${moneyGap(row.benchmarkFinalValueGapKrw)}</td>
          <td class="${row.benchmarkDrawdownGapPct >= 0 ? "positive" : "negative"}">${signed(row.benchmarkDrawdownGapPct)}</td>
          <td>${number(row.sharpe)}</td>
          <td>${escapeHtml(assetSetText(row))}<br /><span class="arena-summary">${escapeHtml(row.parameterText || parameterText(row))}</span></td>
          <td><button class="small-action ghost-button" data-apply-arena="${index}" type="button">적용</button></td>
        </tr>
      `
    )
    .join("");
}

function renderHoldingInputs() {
  const strategy = selectedStrategy();
  const tickers = [...new Set([...(strategy?.assets || []).map((asset) => asset.ticker), ...REQUIRED_ASSETS])];
  const existing = new Map(
    [...els.holdingInputs.querySelectorAll("[data-holding-ticker]")].map((row) => [
      row.dataset.holdingTicker,
      {
        quantity: row.querySelector("[data-holding-quantity]")?.value || "0",
        averageCostUsd: row.querySelector("[data-holding-average]")?.value || "0",
      },
    ])
  );
  els.holdingInputs.innerHTML = tickers
    .map((ticker) => {
      const values = existing.get(ticker) || { quantity: "0", averageCostUsd: "0" };
      return `
        <tr data-holding-ticker="${escapeHtml(ticker)}">
          <td>${escapeHtml(ticker)}</td>
          <td><input class="holding-input" data-holding-quantity type="number" min="0" step="0.0001" value="${escapeHtml(values.quantity)}" /></td>
          <td><input class="holding-input" data-holding-average type="number" min="0" step="0.01" value="${escapeHtml(values.averageCostUsd)}" /></td>
        </tr>
      `;
    })
    .join("");
}

async function runOrderSheet() {
  const selected = selectedStrategy();
  if (!selected) return;
  setBusy(true);
  try {
    commitInspectorChanges();
    const data = await api("/api/order-sheet", {
      method: "POST",
      body: JSON.stringify({
        strategy: deepClone(selected),
        portfolio: currentPortfolioInput(),
        rebalanceDays: Number(els.orderDays.value || 1),
        ...requestDateRange(),
      }),
    });
    state.orderSheet = data;
    renderOrderSheet();
  } catch (error) {
    window.alert(error.message || "주문 계산에 실패했습니다.");
    console.error(error);
  } finally {
    setBusy(false);
  }
}

function currentPortfolioInput() {
  return {
    cashUsd: Number(els.orderCashUsd.value || 0),
    ytdRealizedPlKrw: Number(els.orderYtdPl.value || 0),
    ytdDividendsKrw: Number(els.orderYtdDividends.value || 0),
    ytdFeesKrw: Number(els.orderYtdFees.value || 0),
    holdings: [...els.holdingInputs.querySelectorAll("[data-holding-ticker]")]
      .map((row) => ({
        ticker: row.dataset.holdingTicker,
        quantity: Number(row.querySelector("[data-holding-quantity]")?.value || 0),
        averageCostUsd: Number(row.querySelector("[data-holding-average]")?.value || 0),
      }))
      .filter((holding) => holding.quantity > 0),
  };
}

function renderOrderSheet() {
  const sheet = state.orderSheet;
  if (!sheet) {
    els.orderSummary.textContent = "현재 보유 수량과 평단을 입력한 뒤 주문 계산을 실행하세요.";
    els.orderTable.innerHTML = "";
    return;
  }
  els.orderSummary.innerHTML = `<strong>${escapeHtml(regimeLabel(sheet.regime))}</strong> · 판단 ${escapeHtml(sheet.decisionDate)} · 실행 ${escapeHtml(sheet.executionDate)} · 평가 ${money(sheet.currentValueKrw)} · 예상 수수료 ${money(sheet.estimatedFeesKrw)}`;
  els.orderTable.innerHTML = (sheet.orders || [])
    .map(
      (order) => `
        <tr>
          <td class="${order.action === "buy" ? "positive" : "negative"}">${order.action === "buy" ? "매수" : "매도"}</td>
          <td>${escapeHtml(order.ticker)}</td>
          <td>${number(order.quantity)}</td>
          <td>${moneyUsd(order.grossUsd)}</td>
          <td>${money(order.feeKrw)}</td>
          <td class="${order.estRealizedPlKrw >= 0 ? "positive" : "negative"}">${moneyGap(order.estRealizedPlKrw)}</td>
        </tr>
      `
    )
    .join("");
}

function sortedArenaRows() {
  const rows = [...state.arena];
  const { key, dir } = state.arenaSort;
  rows.sort((a, b) => {
    const av = a[key];
    const bv = b[key];
    if (av === bv) return 0;
    const result = av > bv ? 1 : -1;
    return dir === "asc" ? result : -result;
  });
  return rows;
}

function sortArena(key) {
  if (state.arenaSort.key === key) {
    state.arenaSort.dir = state.arenaSort.dir === "asc" ? "desc" : "asc";
  } else {
    state.arenaSort = { key, dir: key === "rank" ? "asc" : "desc" };
  }
  renderArena();
}

function handleStrategyListClick(event) {
  const deleteButton = event.target.closest("[data-delete-strategy]");
  if (deleteButton) {
    deleteStrategy(deleteButton.dataset.deleteStrategy);
    return;
  }
  const button = event.target.closest("[data-strategy-id]");
  if (!button) return;
  commitInspectorChanges();
  state.selectedId = button.dataset.strategyId;
  resetChartRange();
  renderAll();
}

async function handleArenaTableClick(event) {
  const button = event.target.closest("[data-apply-arena]");
  if (!button) return;
  const rows = sortedArenaRows();
  const row = rows[Number(button.dataset.applyArena)];
  if (!row?.strategy) return;
  const candidate = normalizeStrategyForUI(deepClone(row.strategy));
  candidate.id = uniqueStrategyId(`${candidate.id || "candidate"}-applied`);
  candidate.name = candidate.name.replace(/\s*Arena$/i, "") + " 후보";
  candidate.description = describeStrategy(candidate);
  state.strategies.push(candidate);
  state.selectedId = candidate.id;
  await postBacktest(state.strategies);
}

async function deleteStrategy(id) {
  const strategy = selectedStrategyById(id);
  if (!strategy) return;
  if (!window.confirm(`'${strategy.name}' 전략을 삭제할까요?`)) return;
  const index = state.strategies.findIndex((item) => item.id === id);
  state.strategies = state.strategies.filter((item) => item.id !== id);
  if (state.selectedId === id) {
    state.selectedId = state.strategies[Math.min(index, state.strategies.length - 1)]?.id || state.strategies[0]?.id || null;
  }
  state.arena = [];
  await postBacktest(state.strategies);
}

async function restoreDefaultBenchmarks() {
  const existing = new Set(state.strategies.map((strategy) => strategy.id));
  const restored = state.defaultStrategies.filter((strategy) => !existing.has(strategy.id)).map((strategy) => deepClone(strategy));
  if (!restored.length) return;
  state.strategies = [...restored, ...state.strategies];
  state.selectedId = state.selectedId || restored[0].id;
  await postBacktest(state.strategies);
}

async function resetWorkspaceToDefaults() {
  if (!window.confirm("저장된 전략 작업공간을 지우고 기본값으로 초기화할까요?")) return;
  localStorage.removeItem(WORKSPACE_STORAGE_KEY);
  state.strategies = state.defaultStrategies.map((strategy) => deepClone(strategy));
  state.selectedId = state.strategies[0]?.id || null;
  state.arena = [];
  await postBacktest(state.strategies);
}

function handleInspectorInput() {
  commitInspectorChanges();
  persistWorkspace();
  syncInspectorLabels();
}

function commitInspectorChanges() {
  const strategy = selectedStrategy();
  if (!strategy) return;
  strategy.initialKrw = Number(els.initialInput.value || 0);
  strategy.initialUsd = Number(strategy.initialUsd || 0);
  strategy.cashflow = strategy.cashflow || {};
  strategy.cashflow.monthlySalaryKrw = Number(els.salaryInput.value || 0);
  strategy.cashflow.salaryDepositDay = strategy.cashflow.salaryDepositDay || 20;
  strategy.cashflow.bonuses = strategy.cashflow.bonuses || [];
  strategy.rule = strategy.rule || {};
  strategy.rule.mode = els.ruleModeSelect.value;
  strategy.rule.referenceTicker = els.referenceSelect.value || strategy.assets[0]?.ticker || "QQQ";
  strategy.rule.lookbackDays = Number(els.lookbackInput.value || 60);
  if (strategy.rule.mode === CLASSIFIER_MODE) {
    strategy.rule.bullThresholdPct = 999;
    strategy.rule.bearThresholdPct = -999;
    ensureTargetsForMode(strategy);
  } else if (strategy.rule.mode === BUY_HOLD_MODE) {
    strategy.rule.bullThresholdPct = 999;
    strategy.rule.bearThresholdPct = -999;
    delete strategy.transitionRules;
  } else if (strategy.rule.mode === CONDITION_BUILDER_MODE) {
    strategy.rule.bullThresholdPct = 999;
    strategy.rule.bearThresholdPct = -999;
    strategy.rule.bullConditions = strategy.rule.bullConditions || [];
    strategy.rule.bearConditions = strategy.rule.bearConditions || [];
    delete strategy.transitionRules;
  } else {
    strategy.rule.bullThresholdPct = Number(els.bullInput.value || 3);
    strategy.rule.bearThresholdPct = Number(els.bearInput.value || -6);
    delete strategy.transitionRules;
  }
  strategy.rebalanceIntervalDays = Number(els.rebalanceIntervalInput.value || 21);
  strategy.onRegimeChangeDuringRebalance = els.changePolicySelect.value || "restart";
  strategy.rebalanceStepPct = Number(els.rebalanceStepInput.value || 1);
  strategy.dividendTaxRate = Number(els.taxInput.value || 0.15);
  strategy.taxModel = {
    ...(strategy.taxModel || {}),
    dividendWithholdingRate: strategy.dividendTaxRate,
    capitalGainsTaxRate: 0.22,
    capitalGainsDeductionKrw: 2500000,
    financialIncomeThresholdKrw: 20000000,
    comprehensiveIncomeSurtaxEnabled: true,
  };
  strategy.tradingCost = { feeRate: 0.001 };
}

function syncInspectorLabels() {
  const mode = els.ruleModeSelect.value;
  els.simpleRuleControls.hidden = mode === CLASSIFIER_MODE || mode === BUY_HOLD_MODE || mode === CONDITION_BUILDER_MODE;
  els.referenceSelect.closest("label").hidden = mode === BUY_HOLD_MODE;
  els.lookbackInput.closest("label").hidden = mode === CLASSIFIER_MODE || mode === BUY_HOLD_MODE;
  els.changePolicySelect.closest("label").hidden = mode === CLASSIFIER_MODE;
  els.lookbackLabel.textContent = `${Math.round(Number(els.lookbackInput.value || 0))}일`;
  els.bullLabel.textContent = `${number(els.bullInput.value)}%`;
  els.bearLabel.textContent = `${number(els.bearInput.value)}%`;
  els.rebalanceStepLabel.textContent = percent(Number(els.rebalanceStepInput.value || 0));
  els.taxLabel.textContent = percent(Number(els.taxInput.value || 0));
}

function openStrategyModal(templateName) {
  const current = selectedStrategy();
  let base;
  state.builderMode = templateName === "edit" ? "edit" : "new";
  if (templateName === "edit" && current) {
    base = deepClone(current);
  } else if (templateName === "clone" && current) {
    base = deepClone(current);
    base.id = uniqueStrategyId(`${base.id || "strategy"}-copy`);
    base.name = `${base.name || "전략"} 복제`;
  } else {
    base = deepClone(templateStrategy(templateName) || current || blankStrategy());
    base.id = uniqueStrategyId(base.id || slugify(base.name));
  }
  state.builder = normalizeStrategyForUI(base);
  state.builderTransitionDuration = representativeTransitionDuration(state.builder);
  els.strategyModalTitle.textContent = state.builderMode === "edit" ? "전략 수정" : "전략 만들기";
  els.strategyError.textContent = "";
  renderBuilder();
  els.strategyModal.classList.remove("hidden");
}

function closeStrategyModal() {
  els.strategyModal.classList.add("hidden");
  state.builder = null;
}

function handleModalClick(event) {
  if (event.target === els.strategyModal) closeStrategyModal();
  const normalizeButton = event.target.closest("[data-normalize-regime]");
  if (normalizeButton && state.builder) {
    balanceCashForRegime(state.builder, normalizeButton.dataset.normalizeRegime);
    renderBuilderAllocationMatrix();
    return;
  }
  const normalizeTransitionButton = event.target.closest("[data-normalize-transition]");
  if (normalizeTransitionButton && state.builder) {
    balanceCashForTransition(state.builder, Number(normalizeTransitionButton.dataset.normalizeTransition));
    renderBuilderTransitionRules();
    return;
  }
  const removeAssetButton = event.target.closest("[data-remove-asset]");
  if (removeAssetButton && state.builder) {
    removeBuilderAsset(Number(removeAssetButton.dataset.removeAsset));
    renderBuilder();
    return;
  }
  const removeBonusButton = event.target.closest("[data-remove-bonus]");
  if (removeBonusButton && state.builder) {
    state.builder.cashflow.bonuses.splice(Number(removeBonusButton.dataset.removeBonus), 1);
    renderBuilderBonuses();
  }
  const removeRecurringBonusButton = event.target.closest("[data-remove-recurring-bonus]");
  if (removeRecurringBonusButton && state.builder) {
    state.builder.cashflow.recurringBonuses.splice(Number(removeRecurringBonusButton.dataset.removeRecurringBonus), 1);
    renderBuilderRecurringBonuses();
  }
  const addConditionButton = event.target.closest("[data-add-condition]");
  if (addConditionButton && state.builder) {
    addBuilderCondition(addConditionButton.dataset.addCondition);
    renderConditionBuilder();
  }
  const removeConditionButton = event.target.closest("[data-remove-condition]");
  if (removeConditionButton && state.builder) {
    removeBuilderCondition(removeConditionButton.dataset.group, Number(removeConditionButton.dataset.removeCondition));
    renderConditionBuilder();
  }
}

function handleBuilderInput(event) {
  if (!state.builder) return;
  const target = event.target;
  if (target.matches("[data-allocation-cell]")) {
    const regime = target.dataset.regime;
    const ticker = target.dataset.ticker;
    state.builder.portfolioTargets[regime] = state.builder.portfolioTargets[regime] || {};
    state.builder.portfolioTargets[regime][ticker] = Number(target.value || 0) / 100;
    syncMatrixTotals();
    return;
  }
  if (target.matches("[data-transition-cell]") || target.matches("[data-transition-duration]")) {
    updateTransitionFromDom();
    syncTransitionTotals();
    return;
  }
  if (target.matches("[data-bonus-field]")) {
    updateBonusFromDom();
    return;
  }
  if (target.matches("[data-recurring-bonus-field]")) {
    updateRecurringBonusFromDom();
    return;
  }
  if (target.matches("[data-condition-field]")) {
    updateConditionsFromDom();
    return;
  }
  if (target.matches("[data-classifier-term]") || target.matches("[data-classifier-boundary]") || target.matches("[data-adjustment-field]")) {
    updateClassifierConfigFromDom();
    renderClassifierPreview();
    return;
  }
  readBuilderControls();
  syncBuilderLabels();
}

function handleBuilderChange(event) {
  if (!state.builder) return;
  const target = event.target;
  if (target === els.addAssetRow || target === els.addBonusRow) return;
  if (target.id === "builder-rule-mode") {
    readBuilderControls();
    ensureTargetsForMode(state.builder);
    renderBuilder();
    return;
  }
  if (target.matches("[data-asset-ticker]")) {
    changeBuilderAssetTicker(Number(target.dataset.assetTicker), target.value);
    renderBuilder();
    return;
  }
  if (target.matches("[data-asset-kind]")) {
    const asset = state.builder.assets[Number(target.dataset.assetKind)];
    if (asset) asset.kind = target.value;
    renderBuilderAssets();
    return;
  }
  readBuilderControls();
}

els.addAssetRow.addEventListener("click", () => {
  if (!state.builder) return;
  const ticker = els.builderAssetSelect.value;
  if (!ticker || state.builder.assets.some((asset) => asset.ticker === ticker)) return;
  state.builder.assets.push(makeAsset(ticker));
  for (const regime of strategyRegimes(state.builder)) {
    state.builder.portfolioTargets[regime] = state.builder.portfolioTargets[regime] || {};
    state.builder.portfolioTargets[regime][ticker] = 0;
  }
  ensureTransitionRulesForBuilder(state.builder);
  renderBuilder();
});

els.annualBonusButton.addEventListener("click", () => {
  if (!state.builder) return;
  state.builder.cashflow.recurringBonuses = [annualDecemberRecurringBonus(12000000)];
  renderBuilderRecurringBonuses();
});

els.addRecurringBonusRow.addEventListener("click", () => {
  if (!state.builder) return;
  state.builder.cashflow.recurringBonuses.push(annualDecemberRecurringBonus(0));
  renderBuilderRecurringBonuses();
});

els.applyTransitionDuration.addEventListener("click", () => {
  if (!state.builder) return;
  ensureTransitionRulesForBuilder(state.builder);
  const duration = Math.max(1, Math.round(Number(els.builderTransitionDuration.value || 10)));
  for (const rule of state.builder.transitionRules) rule.durationDays = duration;
  renderBuilderTransitionRules();
});

els.addBonusRow.addEventListener("click", () => {
  if (!state.builder) return;
  state.builder.cashflow.bonuses.push({
    date: state.marketSummary?.end || formatDate(new Date()),
    amountKrw: 0,
    description: "성과급",
  });
  renderBuilderBonuses();
});

async function saveStrategyFromBuilder() {
  if (!state.builder) return;
  try {
    readBuilderControls();
    const strategy = prepareBuilderStrategy(state.builder);
    validateStrategyDraft(strategy);
    if (state.builderMode === "edit") {
      const index = state.strategies.findIndex((item) => item.id === strategy.id);
      if (index >= 0) state.strategies[index] = strategy;
    } else {
      strategy.id = uniqueStrategyId(strategy.id);
      state.strategies.push(strategy);
    }
    state.selectedId = strategy.id;
    closeStrategyModal();
    await postBacktest(state.strategies);
  } catch (error) {
    els.strategyError.textContent = error.message;
  }
}

function renderBuilder() {
  const strategy = state.builder;
  if (!strategy) return;
  els.builderName.value = strategy.name || "";
  els.builderRuleMode.value = strategy.rule.mode || "ma_deviation";
  populateTickerSelect(els.builderReference, strategy.rule.referenceTicker || strategy.assets[0]?.ticker || "QQQ");
  els.builderBull.value = strategy.rule.mode === CLASSIFIER_MODE || strategy.rule.mode === BUY_HOLD_MODE || strategy.rule.mode === CONDITION_BUILDER_MODE ? 3 : numberOr(strategy.rule.bullThresholdPct, 3);
  els.builderBear.value = strategy.rule.mode === CLASSIFIER_MODE || strategy.rule.mode === BUY_HOLD_MODE || strategy.rule.mode === CONDITION_BUILDER_MODE ? -6 : numberOr(strategy.rule.bearThresholdPct, -6);
  els.builderLookback.value = numberOr(strategy.rule.lookbackDays, 60);
  els.builderTransitionDuration.value = state.builderTransitionDuration;
  document.querySelectorAll(".simple-rule-field").forEach((node) => {
    node.hidden = strategy.rule.mode === CLASSIFIER_MODE || strategy.rule.mode === BUY_HOLD_MODE || strategy.rule.mode === CONDITION_BUILDER_MODE;
  });
  els.builderReference.closest("label").hidden = strategy.rule.mode === BUY_HOLD_MODE;
  els.builderTransitionDuration.closest("label").hidden = strategy.rule.mode !== CLASSIFIER_MODE;
  els.applyTransitionDuration.hidden = strategy.rule.mode !== CLASSIFIER_MODE;
  els.builderRebalanceSection.hidden = strategy.rule.mode === CLASSIFIER_MODE;
  els.builderInitialUsd.value = numberOr(strategy.initialKrw, 30000000);
  els.builderMonthlySalary.value = numberOr(strategy.cashflow.monthlySalaryKrw, 0);
  els.builderDepositDay.value = numberOr(strategy.cashflow.salaryDepositDay, 20);
  els.builderTaxRate.value = numberOr(strategy.dividendTaxRate, 0.15);
  els.builderRebalanceInterval.value = String(numberOr(strategy.rebalanceIntervalDays, 21));
  els.builderChangePolicy.value = strategy.onRegimeChangeDuringRebalance || "restart";
  els.builderRebalanceStep.value = numberOr(strategy.rebalanceStepPct, 1);
  renderBuilderAssetSelect();
  renderBuilderAssets();
  renderBuilderAllocationMatrix();
  renderConditionBuilder();
  renderClassifierEditor();
  renderBuilderTransitionRules();
  renderBuilderRecurringBonuses();
  renderBuilderBonuses();
  syncBuilderLabels();
}

function renderBuilderAssetSelect() {
  const selected = new Set(state.builder.assets.map((asset) => asset.ticker));
  const options = assetUniverse()
    .filter((ticker) => !selected.has(ticker))
    .map((ticker) => `<option value="${escapeHtml(ticker)}">${escapeHtml(ticker)} · ${escapeHtml(assetName(ticker))}</option>`);
  els.builderAssetSelect.innerHTML = options.join("") || `<option value="">추가할 자산 없음</option>`;
}

function renderBuilderAssets() {
  const used = new Set(state.builder.assets.map((asset) => asset.ticker));
  els.assetBuilder.innerHTML = state.builder.assets
    .map((asset, index) => {
      const tickers = assetUniverse().filter((ticker) => ticker === asset.ticker || !used.has(ticker));
      const tickerOptions = tickers
        .map((ticker) => `<option value="${escapeHtml(ticker)}" ${ticker === asset.ticker ? "selected" : ""}>${escapeHtml(ticker)} · ${escapeHtml(assetName(ticker))}</option>`)
        .join("");
      const kindOptions = Object.entries(kindLabels)
        .filter(([kind]) => kind !== "cash")
        .map(([kind, label]) => `<option value="${kind}" ${kind === asset.kind ? "selected" : ""}>${label}</option>`)
        .join("");
      return `
        <div class="asset-row">
          <label>
            티커
            <select data-asset-ticker="${index}">${tickerOptions}</select>
          </label>
          <label>
            종류
            <select data-asset-kind="${index}">${kindOptions}</select>
          </label>
          <button class="ghost-button" data-remove-asset="${index}" type="button">삭제</button>
        </div>
      `;
    })
    .join("");
}

function renderBuilderAllocationMatrix() {
  const regimes = strategyRegimes(state.builder);
  const tickers = [...state.builder.assets.map((asset) => asset.ticker), CASH_TICKER];
  const head = tickers.map((ticker) => `<th>${escapeHtml(ticker === CASH_TICKER ? "현금" : ticker)}</th>`).join("");
  const body = regimes
    .map((regime) => {
      const targets = state.builder.portfolioTargets[regime] || {};
      const cells = tickers
        .map((ticker) => {
          const value = Math.round((targets[ticker] || 0) * 1000) / 10;
          return `
            <td>
              <input data-allocation-cell data-regime="${regime}" data-ticker="${ticker}" type="number" min="0" max="100" step="1" value="${value}" />
            </td>
          `;
        })
        .join("");
      return `
        <tr>
          <td>${regimeLabel(regime)}</td>
          ${cells}
          <td><span class="row-total" data-row-total="${regime}">0%</span></td>
          <td><button class="small-action ghost-button" data-normalize-regime="${regime}" type="button">현금 맞춤</button></td>
        </tr>
      `;
    })
    .join("");
  els.allocationMatrix.innerHTML = `
    <table class="allocation-matrix">
      <thead>
        <tr>
          <th>국면</th>
          ${head}
          <th>합계</th>
          <th></th>
        </tr>
      </thead>
      <tbody>${body}</tbody>
    </table>
  `;
  syncMatrixTotals();
}

function renderBuilderTransitionRules() {
  if (!els.transitionBuilder || !els.transitionBuilderSection || !state.builder) return;
  const isClassifier = state.builder.rule.mode === CLASSIFIER_MODE;
  els.transitionBuilderSection.hidden = !isClassifier;
  if (!isClassifier) {
    els.transitionBuilder.innerHTML = "";
    return;
  }
  ensureTransitionRulesForBuilder(state.builder);
  const tickers = [...state.builder.assets.map((asset) => asset.ticker), CASH_TICKER];
  const head = tickers.map((ticker) => `<th>${escapeHtml(ticker === CASH_TICKER ? "현금" : ticker)}</th>`).join("");
  const body = state.builder.transitionRules
    .map((rule, index) => {
      const cells = tickers
        .map((ticker) => {
          const value = Math.round((Number(rule.targets?.[ticker] || 0)) * 1000) / 10;
          return `
            <td>
              <input data-transition-cell data-transition-index="${index}" data-ticker="${ticker}" type="number" min="0" max="100" step="1" value="${value}" />
            </td>
          `;
        })
        .join("");
      return `
        <tr>
          <td>${escapeHtml(regimeLabel(rule.from))} → ${escapeHtml(regimeLabel(rule.to))}</td>
          ${cells}
          <td><input class="duration-input" data-transition-duration data-transition-index="${index}" type="number" min="1" max="252" step="1" value="${numberOr(rule.durationDays, 10)}" /></td>
          <td><span class="row-total" data-transition-total="${index}">0%</span></td>
          <td><button class="small-action ghost-button" data-normalize-transition="${index}" type="button">현금 맞춤</button></td>
        </tr>
      `;
    })
    .join("");
  els.transitionBuilder.innerHTML = `
    <table class="allocation-matrix transition-matrix">
      <thead>
        <tr>
          <th>전환</th>
          ${head}
          <th>기간</th>
          <th>합계</th>
          <th></th>
        </tr>
      </thead>
      <tbody>${body}</tbody>
    </table>
  `;
  syncTransitionTotals();
}

function renderConditionBuilder() {
  if (!els.conditionBuilder || !els.conditionBuilderSection || !state.builder) return;
  const isConditionMode = state.builder.rule.mode === CONDITION_BUILDER_MODE;
  els.conditionBuilderSection.hidden = !isConditionMode;
  if (!isConditionMode) {
    els.conditionBuilder.innerHTML = "";
    return;
  }
  state.builder.rule.bullOperator = state.builder.rule.bullOperator || "and";
  state.builder.rule.bearOperator = state.builder.rule.bearOperator || "or";
  state.builder.rule.bullConditions = state.builder.rule.bullConditions || [];
  state.builder.rule.bearConditions = state.builder.rule.bearConditions || [];
  els.conditionBuilder.innerHTML = `
    ${conditionGroupHtml("bull", "상승 조건", state.builder.rule.bullOperator, state.builder.rule.bullConditions)}
    ${conditionGroupHtml("bear", "하락 조건", state.builder.rule.bearOperator, state.builder.rule.bearConditions)}
  `;
}

function conditionGroupHtml(group, title, operator, conditions) {
  return `
    <div class="condition-group">
      <div class="bonus-head">
        <span>${title}</span>
        <div class="button-pair">
          <select data-condition-field data-group="${group}" data-key="operator">
            <option value="and" ${operator === "and" ? "selected" : ""}>AND</option>
            <option value="or" ${operator === "or" ? "selected" : ""}>OR</option>
          </select>
          <button class="ghost-button" data-add-condition="${group}" type="button">조건 추가</button>
        </div>
      </div>
      <div class="condition-rows">
        ${
          conditions
            .map((condition, index) => conditionRowHtml(group, condition, index))
            .join("") || `<span class="arena-summary">조건 없음</span>`
        }
      </div>
    </div>
  `;
}

function conditionRowHtml(group, condition, index) {
  const tickerOptions = conditionTickerUniverse()
    .map((ticker) => `<option value="${escapeHtml(ticker)}" ${ticker === condition.ticker ? "selected" : ""}>${escapeHtml(ticker)}</option>`)
    .join("");
  const indicatorOptions = Object.entries(signalIndicatorLabels)
    .map(([key, label]) => `<option value="${key}" ${key === condition.indicator ? "selected" : ""}>${label}</option>`)
    .join("");
  const comparatorOptions = Object.entries(comparatorLabels)
    .map(([key, label]) => `<option value="${key}" ${key === condition.comparator ? "selected" : ""}>${label}</option>`)
    .join("");
  return `
    <div class="condition-row">
      <select data-condition-field data-group="${group}" data-index="${index}" data-key="ticker">${tickerOptions}</select>
      <select data-condition-field data-group="${group}" data-index="${index}" data-key="indicator">${indicatorOptions}</select>
      <input data-condition-field data-group="${group}" data-index="${index}" data-key="lookbackDays" type="number" min="2" max="252" step="1" value="${numberOr(condition.lookbackDays, 20)}" />
      <select data-condition-field data-group="${group}" data-index="${index}" data-key="comparator">${comparatorOptions}</select>
      <input data-condition-field data-group="${group}" data-index="${index}" data-key="threshold" type="number" step="0.1" value="${numberOr(condition.threshold, 0)}" />
      <button class="ghost-button" data-remove-condition="${index}" data-group="${group}" type="button">삭제</button>
    </div>
  `;
}

function renderClassifierEditor() {
  if (!els.classifierEditor || !els.classifierEditorSection || !state.builder) return;
  const isClassifier = state.builder.rule.mode === CLASSIFIER_MODE;
  els.classifierEditorSection.hidden = !isClassifier;
  if (!isClassifier) {
    els.classifierEditor.innerHTML = "";
    els.classifierPreview.innerHTML = "";
    return;
  }
  state.builder.classifierConfig = normalizeClassifierConfig(state.builder.classifierConfig);
  document.querySelectorAll("[data-classifier-tab]").forEach((button) => {
    button.classList.toggle("active", button.dataset.classifierTab === state.builderClassifierTab);
  });
  renderClassifierPreview();
  if (state.builderClassifierTab === "boundaries") {
    const b = state.builder.classifierConfig.boundaries;
    els.classifierEditor.innerHTML = `
      <div class="threshold-grid">
        ${classifierBoundaryInput("strongBullMin", "강한상승 >=", b.strongBullMin)}
        ${classifierBoundaryInput("bullMin", "상승 >=", b.bullMin)}
        ${classifierBoundaryInput("bearBelow", "횡보 >", b.bearBelow)}
        ${classifierBoundaryInput("strongBearBelow", "하락 >", b.strongBearBelow)}
      </div>
    `;
  } else if (state.builderClassifierTab === "adjustments") {
    els.classifierEditor.innerHTML = Object.entries(state.builder.classifierConfig.adjustments)
      .map(([key, adjustment]) => adjustmentEditorHtml(key, adjustment))
      .join("");
  } else {
    els.classifierEditor.innerHTML = `
      <div class="classifier-terms">
        ${state.builder.classifierConfig.terms.map((term, index) => classifierTermHtml(term, index)).join("")}
      </div>
    `;
  }
}

function classifierTermHtml(term, index) {
  const isPosition = term.score === "position";
  return `
    <div class="classifier-term">
      <label><input data-classifier-term data-term-index="${index}" data-key="disabled" type="checkbox" ${term.disabled ? "" : "checked"} />${escapeHtml(term.label || term.key)}</label>
      <input data-classifier-term data-term-index="${index}" data-key="weight" type="number" step="1" value="${numberOr(term.weight, 0)}" />
      ${
        isPosition
          ? `<input data-classifier-term data-term-index="${index}" data-key="upperThreshold" type="number" step="0.001" value="${numberOr(term.upperThreshold, 0)}" />
             <input data-classifier-term data-term-index="${index}" data-key="lowerThreshold" type="number" step="0.001" value="${numberOr(term.lowerThreshold, 0)}" />`
          : `<input data-classifier-term data-term-index="${index}" data-key="threshold" type="number" step="0.001" value="${numberOr(term.threshold, 0)}" />`
      }
    </div>
  `;
}

function classifierBoundaryInput(key, label, value) {
  return `<label>${label}<input data-classifier-boundary data-key="${key}" type="number" step="1" value="${numberOr(value, 0)}" /></label>`;
}

function adjustmentEditorHtml(key, adjustment) {
  return `
    <div class="condition-group">
      <label><input data-adjustment-field data-adjustment="${key}" data-key="disabled" type="checkbox" ${adjustment.disabled ? "" : "checked"} />${escapeHtml(adjustmentLabel(key))}</label>
      <div class="threshold-grid">
        ${Object.entries(adjustment.thresholds || {})
          .map(([thresholdKey, value]) => `<label>${escapeHtml(thresholdKey)}<input data-adjustment-field data-adjustment="${key}" data-threshold-key="${thresholdKey}" type="number" step="0.001" value="${numberOr(value, 0)}" /></label>`)
          .join("")}
      </div>
    </div>
  `;
}

function renderClassifierPreview() {
  const latest = selectedResult()?.series?.at(-1);
  const inputs = latest?.regimeInputs;
  if (!latest || !inputs) {
    els.classifierPreview.innerHTML = `<span class="arena-summary">계산 후 최신 공식 preview가 표시됩니다.</span>`;
    return;
  }
  const preview = classifierPreviewFromInputs(inputs, state.builder.classifierConfig);
  els.classifierPreview.innerHTML = `
    <div class="formula-summary">
      <div><span>최신 날짜</span><strong>${escapeHtml(latest.date)}</strong></div>
      <div><span>market_score</span><strong>${number(preview.score)}</strong></div>
      <div><span>최종 국면</span><strong>${escapeHtml(regimeLabel(preview.regime))}</strong></div>
      <div><span>강제 보정</span><strong>${escapeHtml(adjustmentLabel(preview.adjustment))}</strong></div>
    </div>
  `;
}

function renderBuilderRecurringBonuses() {
  const bonuses = state.builder.cashflow.recurringBonuses || [];
  els.recurringBonusBuilder.innerHTML = bonuses
    .map(
      (bonus, index) => `
        <div class="recurring-bonus-row">
          <label>월<input data-recurring-bonus-field data-recurring-index="${index}" data-key="month" type="number" min="1" max="12" step="1" value="${numberOr(bonus.month, 12)}" /></label>
          <label>일<input data-recurring-bonus-field data-recurring-index="${index}" data-key="day" type="number" min="1" max="31" step="1" value="${numberOr(bonus.day, 1)}" /></label>
          <label>금액<input data-recurring-bonus-field data-recurring-index="${index}" data-key="amountKrw" type="number" min="0" step="100000" value="${numberOr(bonus.amountKrw, 0)}" /></label>
          <label>시작<input data-recurring-bonus-field data-recurring-index="${index}" data-key="startYear" type="number" min="1900" max="2100" step="1" value="${numberOr(bonus.startYear, startYear())}" /></label>
          <label>종료<input data-recurring-bonus-field data-recurring-index="${index}" data-key="endYear" type="number" min="1900" max="2100" step="1" value="${numberOr(bonus.endYear, endYear())}" /></label>
          <label>구분<input data-recurring-bonus-field data-recurring-index="${index}" data-key="description" type="text" value="${escapeHtml(bonus.description || "성과급")}" /></label>
          <button class="ghost-button" data-remove-recurring-bonus="${index}" type="button">삭제</button>
        </div>
      `
    )
    .join("");
}

function renderBuilderBonuses() {
  const bonuses = state.builder.cashflow.bonuses || [];
  els.bonusBuilder.innerHTML = bonuses
    .map(
      (bonus, index) => `
        <div class="bonus-row">
          <label>
            날짜
            <input data-bonus-field data-bonus-index="${index}" data-bonus-key="date" type="date" value="${escapeHtml(bonus.date || "")}" />
          </label>
          <label>
            금액
            <input data-bonus-field data-bonus-index="${index}" data-bonus-key="amountKrw" type="number" min="0" step="100000" value="${numberOr(bonus.amountKrw, 0)}" />
          </label>
          <label>
            구분
            <input data-bonus-field data-bonus-index="${index}" data-bonus-key="description" type="text" value="${escapeHtml(bonus.description || "성과급")}" />
          </label>
          <button class="ghost-button" data-remove-bonus="${index}" type="button">삭제</button>
        </div>
      `
    )
    .join("");
}

function readBuilderControls() {
  const strategy = state.builder;
  if (!strategy) return;
  strategy.name = els.builderName.value.trim() || "사용자 전략";
  strategy.rule.mode = els.builderRuleMode.value;
  strategy.rule.referenceTicker = els.builderReference.value || strategy.assets[0]?.ticker || "QQQ";
  strategy.rule.lookbackDays = Number(els.builderLookback.value || 60);
  if (strategy.rule.mode === CLASSIFIER_MODE) {
    strategy.rule.bullThresholdPct = 999;
    strategy.rule.bearThresholdPct = -999;
  } else if (strategy.rule.mode === BUY_HOLD_MODE || strategy.rule.mode === CONDITION_BUILDER_MODE) {
    strategy.rule.bullThresholdPct = 999;
    strategy.rule.bearThresholdPct = -999;
  } else {
    strategy.rule.bullThresholdPct = Number(els.builderBull.value || 3);
    strategy.rule.bearThresholdPct = Number(els.builderBear.value || -6);
  }
  state.builderTransitionDuration = Number(els.builderTransitionDuration.value || 10);
  strategy.initialKrw = Number(els.builderInitialUsd.value || 0);
  strategy.initialUsd = Number(strategy.initialUsd || 0);
  strategy.cashflow.monthlySalaryKrw = Number(els.builderMonthlySalary.value || 0);
  strategy.cashflow.salaryDepositDay = Number(els.builderDepositDay.value || 20);
  strategy.dividendTaxRate = Number(els.builderTaxRate.value || 0.15);
  strategy.taxModel = {
    ...(strategy.taxModel || {}),
    dividendWithholdingRate: strategy.dividendTaxRate,
    capitalGainsTaxRate: 0.22,
    capitalGainsDeductionKrw: 2500000,
    financialIncomeThresholdKrw: 20000000,
    comprehensiveIncomeSurtaxEnabled: true,
  };
  strategy.tradingCost = { feeRate: 0.001 };
  strategy.rebalanceIntervalDays = Number(els.builderRebalanceInterval.value || 21);
  strategy.onRegimeChangeDuringRebalance = els.builderChangePolicy.value || "restart";
  strategy.rebalanceStepPct = Number(els.builderRebalanceStep.value || 1);
  updateRecurringBonusFromDom();
  updateBonusFromDom();
  updateConditionsFromDom();
  updateClassifierConfigFromDom();
}

function syncBuilderLabels() {
  els.builderStepLabel.textContent = percent(Number(els.builderRebalanceStep.value || 0));
}

function syncMatrixTotals() {
  if (!state.builder) return;
  for (const regime of strategyRegimes(state.builder)) {
    const targets = state.builder.portfolioTargets[regime] || {};
    const total = Object.values(targets).reduce((sum, value) => sum + Number(value || 0), 0);
    const node = els.allocationMatrix.querySelector(`[data-row-total="${regime}"]`);
    if (!node) continue;
    const pct = Math.round(total * 100);
    node.textContent = `${pct}%`;
    node.className = `row-total ${Math.abs(total - 1) < 0.005 ? "ok" : "warn"}`;
  }
}

function syncTransitionTotals() {
  if (!state.builder || !els.transitionBuilder) return;
  for (const [index, rule] of (state.builder.transitionRules || []).entries()) {
    const total = Object.values(rule.targets || {}).reduce((sum, value) => sum + Number(value || 0), 0);
    const node = els.transitionBuilder.querySelector(`[data-transition-total="${index}"]`);
    if (!node) continue;
    const pct = Math.round(total * 100);
    node.textContent = `${pct}%`;
    node.className = `row-total ${Math.abs(total - 1) < 0.005 ? "ok" : "warn"}`;
  }
}

function updateTransitionFromDom() {
  if (!state.builder || !els.transitionBuilder) return;
  ensureTransitionRulesForBuilder(state.builder);
  const rows = [...els.transitionBuilder.querySelectorAll("tbody tr")];
  rows.forEach((row, index) => {
    const rule = state.builder.transitionRules[index];
    if (!rule) return;
    rule.targets = {};
    row.querySelectorAll("[data-transition-cell]").forEach((input) => {
      rule.targets[input.dataset.ticker] = Number(input.value || 0) / 100;
    });
    const durationInput = row.querySelector("[data-transition-duration]");
    rule.durationDays = Math.max(1, Math.round(Number(durationInput?.value || 10)));
  });
}

function updateBonusFromDom() {
  if (!state.builder) return;
  const rows = [...els.bonusBuilder.querySelectorAll(".bonus-row")];
  state.builder.cashflow.bonuses = rows.map((row) => ({
    date: row.querySelector('[data-bonus-key="date"]').value,
    amountKrw: Number(row.querySelector('[data-bonus-key="amountKrw"]').value || 0),
    description: row.querySelector('[data-bonus-key="description"]').value.trim() || "성과급",
  }));
}

function updateRecurringBonusFromDom() {
  if (!state.builder || !els.recurringBonusBuilder) return;
  const rows = [...els.recurringBonusBuilder.querySelectorAll(".recurring-bonus-row")];
  state.builder.cashflow.recurringBonuses = rows.map((row, index) => ({
    id: row.querySelector('[data-key="id"]')?.value || `recurring-${index + 1}`,
    month: Number(row.querySelector('[data-key="month"]').value || 12),
    day: Number(row.querySelector('[data-key="day"]').value || 1),
    amountKrw: Number(row.querySelector('[data-key="amountKrw"]').value || 0),
    startYear: Number(row.querySelector('[data-key="startYear"]').value || startYear()),
    endYear: Number(row.querySelector('[data-key="endYear"]').value || endYear()),
    description: row.querySelector('[data-key="description"]').value.trim() || "성과급",
  }));
}

function updateConditionsFromDom() {
  if (!state.builder || !els.conditionBuilder || state.builder.rule.mode !== CONDITION_BUILDER_MODE) return;
  for (const group of ["bull", "bear"]) {
    const operator = els.conditionBuilder.querySelector(`[data-condition-field][data-group="${group}"][data-key="operator"]`)?.value || (group === "bull" ? "and" : "or");
    const rows = [...els.conditionBuilder.querySelectorAll(`.condition-row [data-condition-field][data-group="${group}"][data-key="ticker"]`)].map((input) => input.closest(".condition-row"));
    const conditions = rows.map((row) => ({
      ticker: row.querySelector('[data-key="ticker"]').value,
      source: row.querySelector('[data-key="ticker"]').value.startsWith("^") ? "context" : "",
      indicator: row.querySelector('[data-key="indicator"]').value,
      lookbackDays: Number(row.querySelector('[data-key="lookbackDays"]').value || 20),
      comparator: row.querySelector('[data-key="comparator"]').value,
      threshold: Number(row.querySelector('[data-key="threshold"]').value || 0),
    }));
    if (group === "bull") {
      state.builder.rule.bullOperator = operator;
      state.builder.rule.bullConditions = conditions;
    } else {
      state.builder.rule.bearOperator = operator;
      state.builder.rule.bearConditions = conditions;
    }
  }
}

function updateClassifierConfigFromDom() {
  if (!state.builder || state.builder.rule.mode !== CLASSIFIER_MODE) return;
  state.builder.classifierConfig = normalizeClassifierConfig(state.builder.classifierConfig);
  els.classifierEditor.querySelectorAll("[data-classifier-term]").forEach((input) => {
    const term = state.builder.classifierConfig.terms[Number(input.dataset.termIndex)];
    if (!term) return;
    if (input.dataset.key === "disabled") term.disabled = !input.checked;
    else term[input.dataset.key] = Number(input.value || 0);
  });
  els.classifierEditor.querySelectorAll("[data-classifier-boundary]").forEach((input) => {
    state.builder.classifierConfig.boundaries[input.dataset.key] = Number(input.value || 0);
  });
  els.classifierEditor.querySelectorAll("[data-adjustment-field]").forEach((input) => {
    const adjustment = state.builder.classifierConfig.adjustments[input.dataset.adjustment];
    if (!adjustment) return;
    if (input.dataset.key === "disabled") adjustment.disabled = !input.checked;
    if (input.dataset.thresholdKey) adjustment.thresholds[input.dataset.thresholdKey] = Number(input.value || 0);
  });
}

function addBuilderCondition(group) {
  const key = group === "bear" ? "bearConditions" : "bullConditions";
  state.builder.rule[key] = state.builder.rule[key] || [];
  state.builder.rule[key].push({
    ticker: state.builder.rule.referenceTicker || "QQQ",
    indicator: "lookback_return",
    lookbackDays: 20,
    comparator: group === "bear" ? "lt" : "gt",
    threshold: group === "bear" ? -5 : 3,
  });
}

function removeBuilderCondition(group, index) {
  const key = group === "bear" ? "bearConditions" : "bullConditions";
  state.builder.rule[key] = state.builder.rule[key] || [];
  state.builder.rule[key].splice(index, 1);
}

function changeBuilderAssetTicker(index, nextTicker) {
  const asset = state.builder.assets[index];
  if (!asset || !nextTicker || state.builder.assets.some((item, itemIndex) => itemIndex !== index && item.ticker === nextTicker)) return;
  const previousTicker = asset.ticker;
  asset.ticker = nextTicker;
  asset.name = assetName(nextTicker);
  asset.kind = defaultKind(nextTicker);
  for (const targets of Object.values(state.builder.portfolioTargets)) {
    targets[nextTicker] = Number(targets[nextTicker] || 0) + Number(targets[previousTicker] || 0);
    delete targets[previousTicker];
  }
  for (const rule of state.builder.transitionRules || []) {
    rule.targets = rule.targets || {};
    rule.targets[nextTicker] = Number(rule.targets[nextTicker] || 0) + Number(rule.targets[previousTicker] || 0);
    delete rule.targets[previousTicker];
  }
}

function removeBuilderAsset(index) {
  const asset = state.builder.assets[index];
  if (!asset || state.builder.assets.length <= 1) return;
  state.builder.assets.splice(index, 1);
  for (const targets of Object.values(state.builder.portfolioTargets)) {
    delete targets[asset.ticker];
  }
  for (const rule of state.builder.transitionRules || []) {
    delete rule.targets?.[asset.ticker];
  }
}

function balanceCashForRegime(strategy, regime) {
  const targets = strategy.portfolioTargets[regime] || {};
  const assetTotal = strategy.assets.reduce((sum, asset) => sum + Number(targets[asset.ticker] || 0), 0);
  targets[CASH_TICKER] = Math.max(0, 1 - assetTotal);
  strategy.portfolioTargets[regime] = targets;
}

function balanceCashForTransition(strategy, index) {
  ensureTransitionRulesForBuilder(strategy);
  const rule = strategy.transitionRules[index];
  if (!rule) return;
  rule.targets = rule.targets || {};
  const assetTotal = strategy.assets.reduce((sum, asset) => sum + Number(rule.targets[asset.ticker] || 0), 0);
  rule.targets[CASH_TICKER] = Math.max(0, 1 - assetTotal);
}

function prepareBuilderStrategy(input) {
  const strategy = deepClone(input);
  strategy.id = state.builderMode === "edit" ? strategy.id : uniqueStrategyId(strategy.id || slugify(strategy.name));
  strategy.description = describeStrategy(strategy);
  strategy.assets = uniqueAssets(strategy.assets).filter((asset) => asset.ticker !== CASH_TICKER);
  strategy.cashflow.bonuses = (strategy.cashflow.bonuses || []).filter((bonus) => bonus.date && Number(bonus.amountKrw) > 0);
  strategy.cashflow.recurringBonuses = (strategy.cashflow.recurringBonuses || []).filter((bonus) => Number(bonus.amountKrw) > 0);
  if (strategy.rule.mode !== CONDITION_BUILDER_MODE) {
    delete strategy.rule.bullConditions;
    delete strategy.rule.bearConditions;
    delete strategy.rule.bullOperator;
    delete strategy.rule.bearOperator;
  }
  ensureTargetsForMode(strategy);
  for (const regime of strategyRegimes(strategy)) {
    strategy.portfolioTargets[regime] = normalizeWeights(strategy.portfolioTargets[regime] || {});
  }
  if (strategy.rule.mode === CLASSIFIER_MODE) {
    strategy.rule.bullThresholdPct = 999;
    strategy.rule.bearThresholdPct = -999;
    ensureTransitionRulesForBuilder(strategy);
    strategy.transitionRules = strategy.transitionRules.map((rule) => ({
      from: rule.from,
      to: rule.to,
      targets: normalizeWeights(rule.targets || {}),
      durationDays: Math.max(1, Math.round(Number(rule.durationDays || state.builderTransitionDuration || 10))),
    }));
    strategy.rebalanceIntervalDays = 1;
    strategy.rebalanceStepPct = 1;
    strategy.classifierConfig = normalizeClassifierConfig(strategy.classifierConfig);
  } else if (strategy.rule.mode === BUY_HOLD_MODE) {
    delete strategy.transitionRules;
    delete strategy.classifierConfig;
    strategy.rule.bullThresholdPct = 999;
    strategy.rule.bearThresholdPct = -999;
  } else if (strategy.rule.mode === CONDITION_BUILDER_MODE) {
    delete strategy.transitionRules;
    delete strategy.classifierConfig;
    strategy.rule.bullOperator = strategy.rule.bullOperator || "and";
    strategy.rule.bearOperator = strategy.rule.bearOperator || "or";
    strategy.rule.bullConditions = strategy.rule.bullConditions || [];
    strategy.rule.bearConditions = strategy.rule.bearConditions || [];
  } else {
    delete strategy.transitionRules;
    delete strategy.classifierConfig;
  }
  return normalizeStrategyForUI(strategy);
}

function validateStrategyDraft(strategy) {
  if (!strategy.name) throw new Error("전략 이름이 필요합니다.");
  if (!strategy.assets.length) throw new Error("자산을 하나 이상 선택하세요.");
  const groupCounts = {};
  for (const asset of strategy.assets) {
    const group = assetGroupForTicker(asset.ticker);
    if (!group || group === "cash") continue;
    groupCounts[group] = (groupCounts[group] || 0) + 1;
    if (groupCounts[group] > 1) throw new Error(`${group} 그룹에서는 ETF를 하나만 선택할 수 있습니다.`);
  }
  if (!strategy.rule.referenceTicker) throw new Error("기준 티커를 선택하세요.");
  for (const regime of strategyRegimes(strategy)) {
    const targets = strategy.portfolioTargets[regime] || {};
    const total = Object.values(targets).reduce((sum, value) => sum + Number(value || 0), 0);
    if (total <= 0) throw new Error(`${regimeLabel(regime)} 비중이 비어 있습니다.`);
  }
  if (strategy.rule.mode === CLASSIFIER_MODE) {
    if (strategy.transitionRules?.length !== TRANSITION_PAIRS.length) throw new Error("전환 규칙 8개가 필요합니다.");
    for (const rule of strategy.transitionRules) {
      const total = Object.values(rule.targets || {}).reduce((sum, value) => sum + Number(value || 0), 0);
      if (total <= 0) throw new Error(`${regimeLabel(rule.from)}→${regimeLabel(rule.to)} 전환 비중이 비어 있습니다.`);
      if (!Number.isFinite(Number(rule.durationDays)) || Number(rule.durationDays) <= 0) {
        throw new Error(`${regimeLabel(rule.from)}→${regimeLabel(rule.to)} 전환 기간이 필요합니다.`);
      }
    }
  }
}

function assetGroupForTicker(ticker) {
  if (ticker === "QQQ" || ticker === "SPYG") return "index";
  if (ticker === "GPIQ" || ticker === "JEPQ") return "covered_call";
  if (ticker === "TLT" || ticker === "SGOV") return "bond";
  if (ticker === "QLD") return "risk_asset";
  if (ticker === CASH_TICKER) return "cash";
  return "";
}

function normalizeStrategyForUI(strategy) {
  strategy.id = strategy.id || slugify(strategy.name || "strategy");
  strategy.name = strategy.name || "사용자 전략";
  strategy.assets = uniqueAssets(strategy.assets || [makeAsset("QQQ")]);
  strategy.rule = strategy.rule || {};
  strategy.rule.mode = strategy.rule.mode || "ma_deviation";
  strategy.rule.referenceTicker = strategy.rule.referenceTicker || strategy.assets[0]?.ticker || "QQQ";
  strategy.rule.lookbackDays = Number(strategy.rule.lookbackDays || 60);
  strategy.rule.bullThresholdPct = Number(strategy.rule.bullThresholdPct ?? 3);
  strategy.rule.bearThresholdPct = Number(strategy.rule.bearThresholdPct ?? -6);
  strategy.portfolioTargets = strategy.portfolioTargets || {};
  strategy.rebalanceIntervalDays = Number(strategy.rebalanceIntervalDays || 21);
  strategy.rebalanceStepPct = Number(strategy.rebalanceStepPct || 1);
  strategy.onRegimeChangeDuringRebalance = strategy.onRegimeChangeDuringRebalance || "restart";
  strategy.dividendTaxRate = Number(strategy.dividendTaxRate ?? 0.15);
  strategy.cashflow = strategy.cashflow || {};
  strategy.cashflow.monthlySalaryKrw = Number(strategy.cashflow.monthlySalaryKrw || 0);
  strategy.cashflow.salaryDepositDay = Number(strategy.cashflow.salaryDepositDay || 20);
  strategy.cashflow.bonuses = strategy.cashflow.bonuses || [];
  strategy.cashflow.recurringBonuses = strategy.cashflow.recurringBonuses || [];
  collapseAnnualBonusRows(strategy.cashflow);
  strategy.initialKrw = Number(strategy.initialKrw || 30000000);
  strategy.initialUsd = Number(strategy.initialUsd || 0);
  strategy.taxModel = strategy.taxModel || {
    dividendWithholdingRate: strategy.dividendTaxRate,
    capitalGainsTaxRate: 0.22,
    capitalGainsDeductionKrw: 2500000,
    financialIncomeThresholdKrw: 20000000,
    comprehensiveIncomeSurtaxEnabled: true,
  };
  strategy.tradingCost = strategy.tradingCost || { feeRate: 0.001 };
  if (strategy.rule.mode === CLASSIFIER_MODE) strategy.classifierConfig = normalizeClassifierConfig(strategy.classifierConfig);
  ensureTargetsForMode(strategy);
  if (strategy.rule.mode === CLASSIFIER_MODE) ensureTransitionRulesForBuilder(strategy);
  return strategy;
}

function ensureTargetsForMode(strategy) {
  const regimes = strategyRegimes(strategy);
  const fallbackBull = strategy.portfolioTargets.bull || firstTarget(strategy) || { [strategy.assets[0]?.ticker || "QQQ"]: 1 };
  const fallbackSideways = strategy.portfolioTargets.sideways || fallbackBull;
  const fallbackBear = strategy.portfolioTargets.bear || fallbackSideways;
  for (const regime of regimes) {
    if (!strategy.portfolioTargets[regime]) {
      if (regime === "strong_bull") strategy.portfolioTargets[regime] = cloneWeights(fallbackBull);
      else if (regime === "strong_bear") strategy.portfolioTargets[regime] = cloneWeights(fallbackBear);
      else if (regime === "sideways") strategy.portfolioTargets[regime] = cloneWeights(fallbackSideways);
      else if (regime === "bear") strategy.portfolioTargets[regime] = cloneWeights(fallbackBear);
      else strategy.portfolioTargets[regime] = cloneWeights(fallbackBull);
    }
    for (const asset of strategy.assets) {
      if (!Number.isFinite(Number(strategy.portfolioTargets[regime][asset.ticker]))) {
        strategy.portfolioTargets[regime][asset.ticker] = 0;
      }
    }
    if (!Number.isFinite(Number(strategy.portfolioTargets[regime][CASH_TICKER]))) {
      strategy.portfolioTargets[regime][CASH_TICKER] = 0;
    }
  }
}

function strategyRegimes(strategy) {
  if (strategy?.rule?.mode === CLASSIFIER_MODE) {
    return CLASSIFIER_REGIMES;
  }
  if (strategy?.rule?.mode === BUY_HOLD_MODE) {
    return ["bull"];
  }
  return SIMPLE_REGIMES;
}

function normalizeClassifierConfig(config) {
  const defaults = defaultClassifierConfig();
  if (!config) return defaults;
  return {
    terms: Array.isArray(config.terms) && config.terms.length ? config.terms.map((term, index) => ({ ...defaults.terms[index], ...term })) : defaults.terms,
    boundaries: { ...defaults.boundaries, ...(config.boundaries || {}) },
    adjustments: Object.fromEntries(
      Object.entries(defaults.adjustments).map(([key, adjustment]) => [
        key,
        {
          ...adjustment,
          ...(config.adjustments?.[key] || {}),
          thresholds: { ...adjustment.thresholds, ...(config.adjustments?.[key]?.thresholds || {}) },
        },
      ])
    ),
  };
}

function defaultClassifierConfig() {
  return {
    terms: [
      { key: "spyRet", label: "SPY 수익률", score: "direction", weight: 4, threshold: 0.006 },
      { key: "spyIntraday", label: "SPY 당일 구조", score: "direction", weight: 2, threshold: 0.003 },
      { key: "spyRangePos", label: "SPY 고저 위치", score: "position", weight: 2, upperThreshold: 0.7, lowerThreshold: 0.3 },
      { key: "rspSpy", label: "RSP 상대강도", score: "direction", weight: 2, threshold: 0.002 },
      { key: "qqqSpy", label: "QQQ 상대강도", score: "direction", weight: 1, threshold: 0.002 },
      { key: "iwmSpy", label: "IWM 상대강도", score: "direction", weight: 1, threshold: 0.002 },
      { key: "vixRet", label: "VIX 변화", score: "direction", weight: -4, threshold: 0.04 },
      { key: "vixZ", label: "VIX z-score", score: "direction", weight: -2, threshold: 0.5 },
      { key: "creditRet", label: "크레딧", score: "direction", weight: 3, threshold: 0.0015 },
      { key: "advRatio", label: "상승 종목", score: "position", weight: 3, upperThreshold: 0.58, lowerThreshold: 0.42 },
      { key: "upVolRatio", label: "상승 거래대금", score: "position", weight: 2, upperThreshold: 0.6, lowerThreshold: 0.4 },
      { key: "relVol", label: "거래량 확인", score: "volume_confirm", weight: 1 },
      { key: "ma20Gap", label: "20일선 괴리", score: "direction", weight: 2, threshold: 0.003 },
      { key: "ma20Slope", label: "20일선 기울기", score: "direction", weight: 1, threshold: 0.002 },
      { key: "bbPos", label: "볼린저 위치", score: "position", weight: 1, upperThreshold: 0.6, lowerThreshold: 0.4 },
      { key: "sectorUpRatio", label: "섹터 참여도", score: "position", weight: 2, upperThreshold: 0.7, lowerThreshold: 0.3 },
      { key: "cycDef", label: "민감-방어", score: "direction", weight: 1, threshold: 0.002 },
    ],
    boundaries: { strongBullMin: 14, bullMin: 7, bearBelow: -7, strongBearBelow: -14 },
    adjustments: {
      mixedBox: { thresholds: { spyAbsRetMax: 0.003, bbMin: 0.45, bbMax: 0.55, advMin: 0.47, advMax: 0.53, upVolMin: 0.45, upVolMax: 0.55 } },
      weakParticipation: { thresholds: { spyRetMin: 0, rspSpyMax: -0.002, advMax: 0.5 } },
      riskOffMinimum: { thresholds: { spyRetMax: 0, vixRetMin: 0.06, creditMax: -0.002, rangeMax: 0.25 } },
      riskOnMinimum: { thresholds: { spyRetMin: 0, vixRetMax: -0.04, creditMin: 0.0015, advMin: 0.6, upVolMin: 0.6 } },
    },
  };
}

function classifierPreviewFromInputs(inputs, config) {
  const safeConfig = normalizeClassifierConfig(config);
  const values = {
    spyRet: inputs.spyRet,
    spyIntraday: inputs.spyIntraday,
    spyRangePos: inputs.spyRangePos,
    rspSpy: inputs.rspSpy,
    qqqSpy: inputs.qqqSpy,
    iwmSpy: inputs.iwmSpy,
    vixRet: inputs.vixRet,
    vixZ: inputs.vixZ,
    creditRet: inputs.creditRet,
    advRatio: inputs.advRatio,
    upVolRatio: inputs.upVolRatio,
    relVol: inputs.relVol,
    ma20Gap: inputs.ma20Gap,
    ma20Slope: inputs.ma20Slope,
    bbPos: inputs.bbPos,
    sectorUpRatio: inputs.sectorUpRatio,
    cycDef: inputs.cycDef,
  };
  let score = 0;
  for (const term of safeConfig.terms) {
    if (term.disabled) continue;
    let termScore = 0;
    if (term.score === "position") {
      termScore = positionScore(values[term.key], term.upperThreshold, term.lowerThreshold);
    } else if (term.score === "volume_confirm") {
      termScore = volumeConfirmScore(inputs.relVol, inputs.spyRet);
    } else {
      termScore = directionScore(values[term.key], term.threshold);
    }
    score += Number(term.weight || 0) * termScore;
  }
  let regime = scoreToRegime(score, safeConfig.boundaries);
  let adjustment = "none";
  const mixedBox = safeConfig.adjustments.mixedBox;
  if (
    adjustmentIsOn(mixedBox) &&
    Math.abs(inputs.spyRet) < threshold(mixedBox, "spyAbsRetMax", 0.003) &&
    inputs.bbPos >= threshold(mixedBox, "bbMin", 0.45) &&
    inputs.bbPos <= threshold(mixedBox, "bbMax", 0.55) &&
    inputs.advRatio >= threshold(mixedBox, "advMin", 0.47) &&
    inputs.advRatio <= threshold(mixedBox, "advMax", 0.53) &&
    inputs.upVolRatio >= threshold(mixedBox, "upVolMin", 0.45) &&
    inputs.upVolRatio <= threshold(mixedBox, "upVolMax", 0.55)
  ) {
    regime = "sideways";
    adjustment = "mixedBox";
  }
  const weakParticipation = safeConfig.adjustments.weakParticipation;
  if (
    adjustmentIsOn(weakParticipation) &&
    inputs.spyRet > threshold(weakParticipation, "spyRetMin", 0) &&
    inputs.rspSpy < threshold(weakParticipation, "rspSpyMax", -0.002) &&
    inputs.advRatio < threshold(weakParticipation, "advMax", 0.5)
  ) {
    regime = weakenOneLevel(regime);
    adjustment = "weakParticipation";
  }
  const riskOff = safeConfig.adjustments.riskOffMinimum;
  if (
    adjustmentIsOn(riskOff) &&
    inputs.spyRet < threshold(riskOff, "spyRetMax", 0) &&
    inputs.vixRet > threshold(riskOff, "vixRetMin", 0.06) &&
    inputs.creditRet < threshold(riskOff, "creditMax", -0.002) &&
    inputs.spyRangePos < threshold(riskOff, "rangeMax", 0.25)
  ) {
    regime = regime === "strong_bear" ? "strong_bear" : "bear";
    adjustment = "riskOffMinimum";
  }
  const riskOn = safeConfig.adjustments.riskOnMinimum;
  if (
    adjustmentIsOn(riskOn) &&
    inputs.spyRet > threshold(riskOn, "spyRetMin", 0) &&
    inputs.vixRet < threshold(riskOn, "vixRetMax", -0.04) &&
    inputs.creditRet > threshold(riskOn, "creditMin", 0.0015) &&
    inputs.advRatio > threshold(riskOn, "advMin", 0.6) &&
    inputs.upVolRatio > threshold(riskOn, "upVolMin", 0.6)
  ) {
    regime = regime === "strong_bull" ? "strong_bull" : "bull";
    adjustment = "riskOnMinimum";
  }
  return { score, regime, adjustment };
}

function directionScore(value, thresholdValue) {
  if (Number(value) >= Number(thresholdValue)) return 1;
  if (Number(value) <= -Number(thresholdValue)) return -1;
  return 0;
}

function positionScore(value, upper, lower) {
  if (Number(value) >= Number(upper)) return 1;
  if (Number(value) <= Number(lower)) return -1;
  return 0;
}

function volumeConfirmScore(relVol, spyRet) {
  if (Number(relVol) >= 1.15 && Number(spyRet) > 0) return 1;
  if (Number(relVol) >= 1.15 && Number(spyRet) < 0) return -1;
  return 0;
}

function scoreToRegime(score, boundaries) {
  if (score >= boundaries.strongBullMin) return "strong_bull";
  if (score >= boundaries.bullMin) return "bull";
  if (score > boundaries.bearBelow) return "sideways";
  if (score > boundaries.strongBearBelow) return "bear";
  return "strong_bear";
}

function weakenOneLevel(regime) {
  if (regime === "strong_bull") return "bull";
  if (regime === "bull") return "sideways";
  if (regime === "sideways") return "bear";
  return "strong_bear";
}

function adjustmentIsOn(adjustment) {
  return !adjustment?.disabled;
}

function threshold(adjustment, key, fallback) {
  const value = adjustment?.thresholds?.[key];
  return Number.isFinite(Number(value)) ? Number(value) : fallback;
}

function transitionRulesForTargets(targets, duration) {
  const safeDuration = Math.max(1, Math.round(Number(duration || 10)));
  return TRANSITION_PAIRS.map(([from, to]) => ({
    from,
    to,
    targets: cloneWeights(normalizeWeights(targets[to] || { [CASH_TICKER]: 1 })),
    durationDays: safeDuration,
  }));
}

function ensureTransitionRulesForBuilder(strategy) {
  if (!strategy) return;
  const existing = new Map((strategy.transitionRules || []).map((rule) => [`${rule.from}->${rule.to}`, rule]));
  strategy.transitionRules = TRANSITION_PAIRS.map(([from, to]) => {
    const current = existing.get(`${from}->${to}`) || {};
    const fallbackTargets = strategy.portfolioTargets?.[to] || { [CASH_TICKER]: 1 };
    const targets = cloneWeights(current.targets || fallbackTargets);
    for (const asset of strategy.assets || []) {
      if (!Number.isFinite(Number(targets[asset.ticker]))) targets[asset.ticker] = 0;
    }
    if (!Number.isFinite(Number(targets[CASH_TICKER]))) targets[CASH_TICKER] = 0;
    for (const ticker of Object.keys(targets)) {
      if (ticker !== CASH_TICKER && !(strategy.assets || []).some((asset) => asset.ticker === ticker)) {
        delete targets[ticker];
      }
    }
    return {
      from,
      to,
      targets,
      durationDays: Math.max(1, Math.round(Number(current.durationDays || state.builderTransitionDuration || 10))),
    };
  });
}

function representativeTransitionDuration(strategy) {
  if (!strategy?.transitionRules?.length) return strategy?.rule?.mode === CLASSIFIER_MODE ? 10 : 1;
  return Number(strategy.transitionRules[0].durationDays || 10);
}

function templateStrategy(templateName) {
  if (!templateName || templateName === "blank") return blankStrategy();
  return (
    state.strategies.find((strategy) => strategy.id === templateName) ||
    state.defaultStrategies.find((strategy) => strategy.id === templateName) ||
    state.exampleStrategies.find((strategy) => strategy.id === templateName)
  );
}

function firstTarget(strategy) {
  const key = Object.keys(strategy.portfolioTargets || {})[0];
  return key ? strategy.portfolioTargets[key] : null;
}

function blankStrategy() {
  return normalizeStrategyForUI({
    id: "custom-strategy",
    name: "사용자 전략",
    assets: [makeAsset("QQQ")],
    rule: {
      mode: "ma_deviation",
      referenceTicker: "QQQ",
      lookbackDays: 60,
      bullThresholdPct: 3,
      bearThresholdPct: -6,
    },
    portfolioTargets: {
      bull: { QQQ: 0.8, [CASH_TICKER]: 0.2 },
      sideways: { QQQ: 0.5, [CASH_TICKER]: 0.5 },
      bear: { [CASH_TICKER]: 1 },
    },
    rebalanceIntervalDays: 21,
    rebalanceStepPct: 1,
    onRegimeChangeDuringRebalance: "restart",
    dividendTaxRate: 0.15,
    cashflow: { monthlySalaryKrw: 3000000, salaryDepositDay: 20, recurringBonuses: [annualDecemberRecurringBonus(12000000)], bonuses: [] },
    initialKrw: 30000000,
    initialUsd: 0,
    taxModel: {
      dividendWithholdingRate: 0.15,
      capitalGainsTaxRate: 0.22,
      capitalGainsDeductionKrw: 2500000,
      financialIncomeThresholdKrw: 20000000,
      comprehensiveIncomeSurtaxEnabled: true,
    },
    tradingCost: { feeRate: 0.001 },
  });
}

function annualDecemberRecurringBonus(amountKrw) {
  return {
    id: `annual-dec-${Date.now().toString().slice(-5)}`,
    month: 12,
    day: 20,
    amountKrw,
    startYear: startYear(),
    endYear: endYear(),
    description: "연말 성과급",
  };
}

function startYear() {
  return Number((state.marketSummary?.start || "2010").slice(0, 4)) || 2010;
}

function endYear() {
  return Number((state.marketSummary?.end || "2035").slice(0, 4)) || 2035;
}

function collapseAnnualBonusRows(cashflow) {
  if (cashflow.recurringBonuses?.length || !cashflow.bonuses?.length) return;
  const decBonuses = cashflow.bonuses.filter((bonus) => /^\d{4}-12-20$/.test(bonus.date || ""));
  if (decBonuses.length < 3 || decBonuses.length !== cashflow.bonuses.length) return;
  const amount = Number(decBonuses[0].amountKrw || 0);
  if (!amount || !decBonuses.every((bonus) => Number(bonus.amountKrw || 0) === amount)) return;
  const years = decBonuses.map((bonus) => Number(bonus.date.slice(0, 4))).sort((a, b) => a - b);
  cashflow.recurringBonuses = [{ id: "annual-dec-bonus", month: 12, day: 1, amountKrw: amount, startYear: years[0], endYear: years.at(-1), description: decBonuses[0].description || "연말 성과급" }];
  cashflow.bonuses = [];
}

function drawChart() {
  const canvas = els.chart;
  const rect = canvas.getBoundingClientRect();
  if (!rect.width || !rect.height) return;
  const dpr = window.devicePixelRatio || 1;
  canvas.width = Math.round(rect.width * dpr);
  canvas.height = Math.round(rect.height * dpr);
  const ctx = canvas.getContext("2d");
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.clearRect(0, 0, rect.width, rect.height);
  ctx.fillStyle = "#fffdf8";
  ctx.fillRect(0, 0, rect.width, rect.height);
  const padding = { left: 62, right: 20, top: 24, bottom: 36 };
  const plotW = rect.width - padding.left - padding.right;
  const plotH = rect.height - padding.top - padding.bottom;
  const sourceResults = els.compareToggle.checked ? state.results : [selectedResult()].filter(Boolean);
  const series = sourceResults.filter((result) => result.series?.length);
  if (!series.length || plotW <= 0 || plotH <= 0) {
    els.chartLegend.innerHTML = "";
    return;
  }
  const range = normalizedChartRange(series[0].series.length);
  const selected = selectedResult();
  drawRegimeBackground(ctx, padding, plotW, plotH, selected?.series || series[0].series, range);
  const values = series.flatMap((result) => result.series.slice(range.start, range.end).map((point) => point.valueKrw || point.valueUsd));
  const minValue = Math.min(...values) * 0.96;
  const maxValue = Math.max(...values) * 1.02;
  drawGrid(ctx, rect, padding, minValue, maxValue);

  els.chartLegend.innerHTML = "";
  series.forEach((result, index) => {
    const color = state.palette[index % state.palette.length];
    const points = result.series.slice(range.start, range.end);
    ctx.beginPath();
    points.forEach((point, pointIndex) => {
      const x = padding.left + (pointIndex / Math.max(1, points.length - 1)) * plotW;
      const value = point.valueKrw || point.valueUsd;
      const y = padding.top + (1 - (value - minValue) / Math.max(1, maxValue - minValue)) * plotH;
      if (pointIndex === 0) ctx.moveTo(x, y);
      else ctx.lineTo(x, y);
    });
    ctx.strokeStyle = color;
    ctx.lineWidth = result.strategyId === state.selectedId ? 2.8 : 1.35;
    ctx.globalAlpha = result.strategyId === state.selectedId ? 1 : 0.48;
    ctx.stroke();
    ctx.globalAlpha = 1;

    const item = document.createElement("span");
    item.className = "legend-item";
    item.style.setProperty("--color", color);
    item.textContent = result.strategyName;
    els.chartLegend.appendChild(item);
  });
  drawChartDates(ctx, rect, padding, series[0].series, range);
}

function drawRegimeBackground(ctx, padding, plotW, plotH, fullSeries, range) {
  const points = fullSeries.slice(range.start, range.end);
  if (!points.length) return;
  const step = plotW / Math.max(1, points.length - 1);
  let startIndex = 0;
  let activeColor = chartRegimeFill(chartPointRegime(points[0]));
  for (let i = 1; i <= points.length; i++) {
    const nextColor = i < points.length ? chartRegimeFill(chartPointRegime(points[i])) : null;
    if (nextColor !== activeColor) {
      const x = padding.left + Math.max(0, startIndex - 0.5) * step;
      const width = (i - startIndex) * step;
      if (activeColor) {
        ctx.fillStyle = activeColor;
        ctx.fillRect(x, padding.top, Math.max(1, width), plotH);
      }
      startIndex = i;
      activeColor = nextColor;
    }
  }
}

function chartPointRegime(point) {
  return point?.regimeInputs?.finalRegime || point?.regime;
}

function chartRegimeFill(regime) {
  switch (regime) {
    case "strong_bull":
    case "bull":
      return "rgba(220, 64, 64, 0.10)";
    case "bear":
    case "strong_bear":
      return "rgba(55, 111, 205, 0.10)";
    default:
      return null;
  }
}

function drawGrid(ctx, rect, padding, minValue, maxValue) {
  const plotW = rect.width - padding.left - padding.right;
  const plotH = rect.height - padding.top - padding.bottom;
  ctx.strokeStyle = "#e5ded2";
  ctx.fillStyle = "#756f64";
  ctx.font = "12px Cascadia Code, Consolas, monospace";
  ctx.textAlign = "right";
  ctx.textBaseline = "middle";
  for (let i = 0; i <= 4; i++) {
    const y = padding.top + (plotH / 4) * i;
    ctx.beginPath();
    ctx.moveTo(padding.left, y);
    ctx.lineTo(padding.left + plotW, y);
    ctx.stroke();
    const value = maxValue - ((maxValue - minValue) / 4) * i;
    ctx.fillText(compactMoney(value), padding.left - 10, y);
  }
}

function drawChartDates(ctx, rect, padding, fullSeries, range) {
  const startDate = fullSeries[range.start]?.date || "";
  const endDate = fullSeries[range.end - 1]?.date || "";
  ctx.fillStyle = "#756f64";
  ctx.font = "12px Aptos, Segoe UI, sans-serif";
  ctx.textAlign = "left";
  ctx.fillText(startDate, padding.left, rect.height - 14);
  ctx.textAlign = "right";
  ctx.fillText(endDate, rect.width - padding.right, rect.height - 14);
}

function normalizedChartRange(length) {
  if (!length) return { start: 0, end: 0 };
  if (!state.chartRange) return { start: 0, end: length };
  const minWindow = Math.min(length, 20);
  const start = clampInt(state.chartRange.start, 0, Math.max(0, length - minWindow));
  const end = clampInt(state.chartRange.end, start + minWindow, length);
  return { start, end };
}

function resetChartRange() {
  const length = selectedResult()?.series?.length || 0;
  state.chartRange = { start: 0, end: length };
  drawChart();
}

function zoomChart(factor, anchorRatio = 0.5) {
  const length = selectedResult()?.series?.length || 0;
  if (!length) return;
  const range = normalizedChartRange(length);
  const currentWindow = range.end - range.start;
  const nextWindow = clampInt(Math.round(currentWindow * factor), 20, length);
  const anchor = range.start + currentWindow * anchorRatio;
  let start = Math.round(anchor - nextWindow * anchorRatio);
  start = clampInt(start, 0, Math.max(0, length - nextWindow));
  state.chartRange = { start, end: start + nextWindow };
  drawChart();
}

function panChart(delta) {
  const length = selectedResult()?.series?.length || 0;
  if (!length) return;
  const range = normalizedChartRange(length);
  const windowSize = range.end - range.start;
  const start = clampInt(range.start + delta, 0, Math.max(0, length - windowSize));
  state.chartRange = { start, end: start + windowSize };
  drawChart();
}

function handleChartWheel(event) {
  event.preventDefault();
  const rect = els.chart.getBoundingClientRect();
  const anchorRatio = clamp((event.clientX - rect.left) / rect.width, 0, 1);
  zoomChart(event.deltaY > 0 ? 1.18 : 0.82, anchorRatio);
}

function handleChartPointerDown(event) {
  const length = selectedResult()?.series?.length || 0;
  if (!length) return;
  const range = normalizedChartRange(length);
  state.drag = { x: event.clientX, start: range.start, window: range.end - range.start };
  els.chart.setPointerCapture(event.pointerId);
}

function handleChartPointerMove(event) {
  if (!state.drag) return;
  const length = selectedResult()?.series?.length || 0;
  const rect = els.chart.getBoundingClientRect();
  const pointsPerPixel = state.drag.window / Math.max(1, rect.width);
  const delta = Math.round((state.drag.x - event.clientX) * pointsPerPixel);
  const start = clampInt(state.drag.start + delta, 0, Math.max(0, length - state.drag.window));
  state.chartRange = { start, end: start + state.drag.window };
  drawChart();
}

function handleChartPointerUp(event) {
  if (!state.drag) return;
  state.drag = null;
  if (event.pointerId && els.chart.hasPointerCapture(event.pointerId)) {
    els.chart.releasePointerCapture(event.pointerId);
  }
}

function selectedResult() {
  return state.results.find((result) => result.strategyId === state.selectedId) || state.results[0];
}

function selectedStrategy() {
  return selectedStrategyById(state.selectedId) || state.strategies[0];
}

function selectedStrategyById(id) {
  return state.strategies.find((strategy) => strategy.id === id);
}

function populateTickerSelect(select, selected) {
  const tickers = assetUniverse();
  if (selected && !tickers.includes(selected)) tickers.unshift(selected);
  select.innerHTML = tickers
    .map((ticker) => `<option value="${escapeHtml(ticker)}" ${ticker === selected ? "selected" : ""}>${escapeHtml(ticker)} · ${escapeHtml(assetName(ticker))}</option>`)
    .join("");
  select.value = selected || tickers[0] || "QQQ";
}

function assetUniverse() {
  const set = new Set(REQUIRED_ASSETS);
  for (const strategy of state.strategies) {
    for (const asset of strategy.assets || []) {
      if (REQUIRED_ASSETS.includes(asset.ticker)) set.add(asset.ticker);
    }
  }
  return [...set].sort();
}

function conditionTickerUniverse() {
  const set = new Set(assetUniverse());
  ["SPY", "RSP", "IWM", "HYG", "LQD", "^VIX", "^TNX", "^IRX", "^GSPC"].forEach((ticker) => set.add(ticker));
  return [...set].sort((a, b) => a.localeCompare(b));
}

function makeAsset(ticker) {
  return {
    ticker,
    name: assetName(ticker),
    kind: defaultKind(ticker),
  };
}

function assetName(ticker) {
  return assetMeta[ticker]?.[0] || ticker;
}

function defaultKind(ticker) {
  return assetMeta[ticker]?.[1] || "equity";
}

function kindLabel(value) {
  return kindLabels[value] || value || "자산";
}

function uniqueAssets(assets) {
  const seen = new Set();
  const output = [];
  for (const asset of assets) {
    const ticker = (asset.ticker || asset.Ticker || "").toUpperCase();
    if (!ticker || seen.has(ticker)) continue;
    if (!REQUIRED_ASSETS.includes(ticker)) continue;
    seen.add(ticker);
    output.push({
      ticker,
      name: asset.name || assetName(ticker),
      kind: asset.kind || defaultKind(ticker),
    });
  }
  return output.length ? output : [makeAsset("QQQ")];
}

function normalizeWeights(weights) {
  const output = {};
  let total = 0;
  for (const [ticker, weightRaw] of Object.entries(weights || {})) {
    const weight = Number(weightRaw || 0);
    if (weight <= 0) continue;
    output[ticker] = weight;
    total += weight;
  }
  if (total <= 0) return { [CASH_TICKER]: 1 };
  for (const ticker of Object.keys(output)) output[ticker] = output[ticker] / total;
  return output;
}

function cloneWeights(input) {
  return Object.fromEntries(Object.entries(input || {}).map(([key, value]) => [key, Number(value || 0)]));
}

function uniqueStrategyId(seed) {
  const base = slugify(seed || "strategy");
  const existing = new Set(state.strategies.map((strategy) => strategy.id));
  if (!existing.has(base) || state.builderMode === "edit") return base;
  let index = 2;
  while (existing.has(`${base}-${index}`)) index++;
  return `${base}-${index}`;
}

function describeStrategy(strategy) {
  const assets = (strategy.assets || []).map((asset) => asset.ticker).join(", ");
  const mode = ruleLabels[strategy.rule?.mode] || "전략";
  return `${assets} · ${mode} · ${changePolicyLabels[strategy.onRegimeChangeDuringRebalance] || "전환"}`;
}

function parameterText(row) {
  const parts = [];
  if (row.transitionDurationDays) parts.push(`전환 ${row.transitionDurationDays}일`);
  else if (row.lookbackDays) parts.push(`${row.lookbackDays}일`);
  if (Number.isFinite(row.bullThresholdPct)) parts.push(`상승 ${number(row.bullThresholdPct)}%`);
  if (Number.isFinite(row.bearThresholdPct)) parts.push(`하락 ${number(row.bearThresholdPct)}%`);
  if (Number.isFinite(row.rebalanceStepPct)) parts.push(`매매 ${percent(row.rebalanceStepPct)}`);
  return parts.join(" · ");
}

function selectedArenaBenchmarkIds() {
  return [...els.arenaBenchmarkList.querySelectorAll("[data-arena-benchmark]")]
    .filter((input) => input.checked)
    .map((input) => input.value);
}

function arenaAllowedAssetTickers() {
  if (els.arenaUniverseSelect.value !== "custom") return [];
  return [...els.arenaAssetSelect.selectedOptions].map((option) => option.value);
}

function passBadge(row) {
  if (row.passesMddLimit === false) return `<span class="pass-badge near">MDD초과</span>`;
  return row.beatsBenchmarks ? `<span class="pass-badge pass">통과</span>` : `<span class="pass-badge near">근접</span>`;
}

function assetSetText(row) {
  const assets = Array.isArray(row.assetSet) && row.assetSet.length ? row.assetSet : row.strategy?.assets?.map((asset) => asset.ticker);
  return (assets || []).join(" + ") || row.strategyName || "-";
}

function checkedNumbers(selector, fallback) {
  const values = [...document.querySelectorAll(selector)]
    .filter((input) => input.checked)
    .map((input) => Number(input.value))
    .filter((value) => Number.isFinite(value));
  return values.length ? values : fallback;
}

function sortPair(a, b) {
  return a <= b ? [a, b] : [b, a];
}

function setBusy(isBusy) {
  [
    els.runButton,
    els.refreshButton,
    els.arenaButton,
    els.addStrategyButton,
    els.editStrategyButton,
    els.cloneStrategyButton,
    els.deleteStrategyButton,
    els.restoreDefaultsButton,
    els.resetWorkspaceButton,
    els.orderButton,
    els.annualBonusButton,
    els.addRecurringBonusRow,
    els.addBonusRow,
    els.saveStrategyButton,
  ].forEach((button) => {
    if (button) button.disabled = isBusy;
  });
  if (!isBusy) {
    const hasStrategy = state.strategies.length > 0;
    [els.editStrategyButton, els.cloneStrategyButton, els.deleteStrategyButton].forEach((button) => {
      if (button) button.disabled = !hasStrategy;
    });
    if (els.arenaButton) {
      els.arenaButton.disabled = !hasStrategy || selectedArenaBenchmarkIds().length === 0;
    }
    if (els.orderButton) els.orderButton.disabled = !hasStrategy;
  }
}

function money(value) {
  if (!Number.isFinite(Number(value))) return "-";
  return new Intl.NumberFormat("ko-KR", { style: "currency", currency: "KRW", maximumFractionDigits: 0 }).format(value);
}

function moneyUsd(value) {
  if (!Number.isFinite(Number(value))) return "-";
  return new Intl.NumberFormat("en-US", { style: "currency", currency: "USD", maximumFractionDigits: 2 }).format(value);
}

function moneyGap(value) {
  if (!Number.isFinite(Number(value))) return "-";
  const numeric = Number(value);
  const sign = numeric > 0 ? "+" : "";
  return `${sign}${money(numeric)}`;
}

function compactMoney(value) {
  if (!Number.isFinite(Number(value))) return "-";
  return new Intl.NumberFormat("ko-KR", { notation: "compact", style: "currency", currency: "KRW", maximumFractionDigits: 1 }).format(value);
}

function signed(value) {
  if (!Number.isFinite(Number(value))) return "-";
  const numeric = Number(value);
  const sign = numeric > 0 ? "+" : "";
  return `${sign}${numeric.toFixed(1)}%`;
}

function ratioPct(value) {
  if (!Number.isFinite(Number(value))) return "-";
  return `${(Number(value) * 100).toFixed(2)}%`;
}

function ratioValue(value) {
  if (!Number.isFinite(Number(value))) return "-";
  return Number(value).toFixed(2);
}

function number(value) {
  if (!Number.isFinite(Number(value))) return "-";
  return Number(value).toLocaleString("en-US", { maximumFractionDigits: 1 });
}

function percent(value) {
  if (!Number.isFinite(Number(value))) return "-";
  return `${Math.round(Number(value) * 100)}%`;
}

function numberOr(value, fallback) {
  return Number.isFinite(Number(value)) ? Number(value) : fallback;
}

function classForValue(valueText) {
  if (typeof valueText !== "string") return "";
  if (valueText.startsWith("+")) return "positive";
  if (valueText.startsWith("-")) return "negative";
  return "";
}

function clamp(value, min, max) {
  return Math.min(max, Math.max(min, value));
}

function clampInt(value, min, max) {
  return Math.round(clamp(value, min, max));
}

function parseDate(value) {
  if (!value) return null;
  const date = new Date(`${value}T00:00:00`);
  return Number.isNaN(date.getTime()) ? null : date;
}

function formatDate(date) {
  return date.toISOString().slice(0, 10);
}

function slugify(value) {
  const ascii = String(value || "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "");
  return ascii || `strategy-${Date.now().toString().slice(-5)}`;
}

function regimeLabel(value) {
  return REGIMES.find((regime) => regime.key === value)?.label || value || "-";
}

function adjustmentLabel(value) {
  const labels = {
    none: "없음",
    mixed_box: "완전 박스권",
    mixedBox: "완전 박스권",
    weak_participation: "참여도 약화",
    weakParticipation: "참여도 약화",
    risk_off_minimum: "위험회피 하한",
    riskOffMinimum: "위험회피 하한",
    risk_on_minimum: "위험선호 하한",
    riskOnMinimum: "위험선호 하한",
  };
  return labels[value] || value || "없음";
}

function escapeHtml(value) {
  return String(value ?? "").replace(/[&<>"']/g, (char) => {
    const entities = { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" };
    return entities[char];
  });
}

function deepClone(value) {
  return structuredClone(value);
}

function loadWorkspace() {
  try {
    const raw = localStorage.getItem(WORKSPACE_STORAGE_KEY);
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

function persistWorkspace() {
  localStorage.setItem(
    WORKSPACE_STORAGE_KEY,
    JSON.stringify({
      strategies: state.strategies,
      selectedId: state.selectedId,
      updatedAt: new Date().toISOString(),
    })
  );
}
