# Market Data

The Go backend reads `data/market_data.json` when it exists. Generate a production-shaped yfinance dataset with:

```powershell
python scripts/fetch_market_data.py --tickers QQQ SPYG QLD GPIQ JEPQ TLT SGOV --start 2017-01-20 --output data/market_data.json
```

The JSON includes adjusted prices, OHLCV, volume, dividends, splits, USD/KRW FX, and market context tickers. If the file is missing or does not cover the required 2017-01-20 to 2025-01-20 period and required ETF universe, the backend uses deterministic proxy-shaped demo data so the app and tests remain runnable without network access.
