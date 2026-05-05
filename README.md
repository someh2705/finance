# KRW Regime ETF Lab

A local full-stack Korean investor strategy lab:

- Python yfinance ingestion writes aligned ETF prices, OHLCV, dividends, splits, context series, and USD/KRW FX data.
- Go backend runs point-in-time regime detection, KRW cashflows, after-tax backtests, MDD-limited arena searches, and today order-sheet recommendations.
- Node.js serves a Korean full-screen financial app UI and proxies API requests to the Go backend.

The supported portfolio assets are `QQQ`, `SPYG`, `QLD`, `GPIQ`, `JEPQ`, `TLT`, `SGOV`, and `USD_CASH`.

## Run

```powershell
npm run dev
```

Open `http://localhost:5173`.

You can also run the two services separately:

```powershell
npm run backend
npm run frontend
```

The backend uses `data/market_data.json` when present. Without that file it falls back to deterministic demo data.

## Fetch Market Data

```powershell
python scripts/fetch_market_data.py --tickers QQQ SPYG QLD GPIQ JEPQ TLT SGOV --start 2017-01-20 --output data/market_data.json
```

The script requires `yfinance` and `pandas`. Default context tickers are `^GSPC`, `^IXIC`, `^VIX`, `^TNX`, and `^IRX`.

## Add Strategies

Use the app's **New Strategy** button to clone the selected strategy or start from a growth, income, or defense template. The backend accepts the same `StrategyConfig` JSON through `POST /api/backtest`.

Minimum shape:

```json
{
  "id": "custom-regime-core",
  "name": "Custom Regime Core",
  "assets": [{ "ticker": "QQQ", "name": "Nasdaq 100 ETF", "kind": "index" }],
  "rule": {
    "mode": "ma_deviation",
    "referenceTicker": "QQQ",
    "lookbackDays": 60,
    "bullThresholdPct": 3,
    "bearThresholdPct": -6
  },
  "portfolioTargets": {
    "bull": { "QQQ": 0.8, "USD_CASH": 0.2 },
    "sideways": { "QQQ": 0.45, "USD_CASH": 0.55 },
    "bear": { "USD_CASH": 1 }
  },
  "rebalanceIntervalDays": 21,
  "rebalanceStepPct": 1,
  "onRegimeChangeDuringRebalance": "restart",
  "dividendTaxRate": 0.15,
  "cashflow": {
    "monthlySalaryKrw": 3000000,
    "salaryDepositDay": 20,
    "recurringBonuses": [{ "id": "annual-dec-bonus", "month": 12, "day": 20, "amountKrw": 12000000 }]
  },
  "initialKrw": 30000000,
  "initialUsd": 0,
  "tradingCost": { "feeRate": 0.001 }
}
```

## API

- `GET /api/demo`: default strategies, backtest comparison, market coverage, and a small arena run.
- `POST /api/backtest`: run supplied strategy configs.
- `POST /api/arena`: generate fixed-grid regime strategy candidates and rank them by after-tax KRW assets under selected MDD limits.
- `POST /api/order-sheet`: generate today’s buy/sell recommendation from current holdings, average costs, and YTD tax inputs.

Regime rules are evaluated from historical data available at each simulated date. Trades execute on the next trading day using the same price basis as imported data. KRW initial cash, salary, and bonus deposits are converted 100% to USD on deposit dates or the next trading day. Dividends are paid into USD cash after withholding, rebalancing sales accrue simplified annual foreign stock capital-gains tax, and each buy/sell execution applies a 0.1% Toss Securities fee.
