#!/usr/bin/env python3
"""Fetch Yahoo Finance market data into the JSON contract consumed by the Go backend.

The backend expects adjusted prices, OHLCV, dividends, splits, macro/context
series, and KRW-per-USD FX values aligned on the same trading dates.
"""

from __future__ import annotations

import argparse
import json
import math
from pathlib import Path
from typing import Any


DEFAULT_TICKERS = [
    "SPY",
    "RSP",
    "QQQ",
    "IWM",
    "HYG",
    "LQD",
    "GPIQ",
    "JEPQ",
    "SPYG",
    "QLD",
    "TLT",
    "SGOV",
    "XLY",
    "XLI",
    "XLK",
    "XLF",
    "XLE",
    "XLP",
    "XLV",
    "XLU",
    "XLC",
    "XLB",
    "XLRE",
]
DEFAULT_CONTEXT_TICKERS = ["^GSPC", "^IXIC", "^VIX", "^TNX", "^IRX"]
CONTEXT_NAMES = {
    "^GSPC": "S&P 500 Index",
    "^IXIC": "Nasdaq Composite",
    "^VIX": "CBOE Volatility Index",
    "^TNX": "10Y Treasury Yield",
    "^IRX": "13W Treasury Bill",
}


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Download market data with yfinance.")
    parser.add_argument("--tickers", nargs="+", default=DEFAULT_TICKERS)
    parser.add_argument("--context-tickers", nargs="*", default=DEFAULT_CONTEXT_TICKERS)
    parser.add_argument("--start", default="2017-01-20")
    parser.add_argument("--end", default=None)
    parser.add_argument("--fx-ticker", default="KRW=X", help="Yahoo symbol for USD/KRW.")
    parser.add_argument("--output", default="data/market_data.json")
    parser.add_argument("--cache-dir", default=".runtime/yfinance-cache")
    return parser.parse_args()


def main() -> None:
    args = parse_args()
    try:
        import pandas as pd
        import yfinance as yf
    except ImportError as exc:
        raise SystemExit(
            "Missing dependency. Install with: python -m pip install yfinance pandas"
        ) from exc

    cache_dir = Path(args.cache_dir)
    cache_dir.mkdir(parents=True, exist_ok=True)
    yf.set_tz_cache_location(str(cache_dir))

    tickers = list(dict.fromkeys(args.tickers))
    history = yf.download(
        tickers=tickers,
        start=args.start,
        end=args.end,
        auto_adjust=False,
        actions=True,
        progress=False,
        group_by="ticker",
        threads=True,
    )
    fx_history = yf.download(
        tickers=args.fx_ticker,
        start=args.start,
        end=args.end,
        auto_adjust=False,
        progress=False,
    )
    context_tickers = list(dict.fromkeys(args.context_tickers))
    context_history = None
    if context_tickers:
        context_history = yf.download(
            tickers=context_tickers,
            start=args.start,
            end=args.end,
            auto_adjust=False,
            progress=False,
            group_by="ticker",
            threads=True,
        )

    if history.empty:
        raise SystemExit("No price data returned from yfinance.")
    if fx_history.empty:
        raise SystemExit("No FX data returned from yfinance.")

    dates = history.index.normalize()
    dates = dates.intersection(fx_history.index.normalize())
    if len(dates) == 0:
        raise SystemExit("No overlapping trading dates between assets and FX.")

    fx_close = select_column(fx_history, "Close").reindex(dates).ffill()
    price_series = {}
    ohlcv_series = {}
    dividend_series = {}
    split_series = {}
    valid_dates = fx_close.notna()

    for ticker in tickers:
        frame = select_ticker(history, ticker, len(tickers))
        adjusted = select_column(frame, "Adj Close").reindex(dates).ffill()
        open_ = select_column(frame, "Open").reindex(dates).ffill()
        high = select_column(frame, "High").reindex(dates).ffill()
        low = select_column(frame, "Low").reindex(dates).ffill()
        close = select_column(frame, "Close").reindex(dates).ffill()
        volume = select_column(frame, "Volume").reindex(dates).fillna(0)
        dividends = select_column(frame, "Dividends", default=0).reindex(dates).fillna(0)
        splits = select_column(frame, "Stock Splits", default=0).reindex(dates).fillna(0)
        if adjusted.isna().all():
            raise SystemExit(f"No adjusted close data for {ticker}.")
        price_series[ticker] = adjusted
        ohlcv_series[ticker] = {
            "open": open_,
            "high": high,
            "low": low,
            "close": close,
            "adjClose": adjusted,
            "volume": volume,
        }
        dividend_series[ticker] = dividends
        split_series[ticker] = splits
        valid_dates = valid_dates & adjusted.notna() & open_.notna() & high.notna() & low.notna() & close.notna()

    dates = dates[valid_dates.to_numpy()]
    if len(dates) == 0:
        raise SystemExit("No dates remain after aligning all tickers and FX.")

    payload: dict[str, Any] = {
        "schemaVersion": "2.0",
        "dates": [date.strftime("%Y-%m-%d") for date in dates],
        "prices": {},
        "ohlcv": {},
        "dividends": {},
        "splits": {},
        "context": {},
        "contextNames": {},
        "fxUsdKrw": to_float_list(fx_close.reindex(dates)),
        "source": "yfinance",
    }

    for ticker in tickers:
        payload["prices"][ticker] = to_float_list(price_series[ticker].reindex(dates))
        payload["ohlcv"][ticker] = {
            field: to_float_list(series.reindex(dates))
            for field, series in ohlcv_series[ticker].items()
        }
        payload["dividends"][ticker] = to_float_list(dividend_series[ticker].reindex(dates))
        payload["splits"][ticker] = to_float_list(split_series[ticker].reindex(dates))

    payload["breadth"] = build_breadth_payload(price_series, ohlcv_series, dates, tickers)

    if context_history is not None and not context_history.empty:
        for ticker in context_tickers:
            try:
                frame = select_ticker(context_history, ticker, len(context_tickers))
                close = select_column(frame, "Close").reindex(dates).ffill().bfill()
            except SystemExit as exc:
                print(f"Skipping context ticker {ticker}: {exc}")
                continue
            if close.isna().all():
                print(f"Skipping context ticker {ticker}: no close data")
                continue
            payload["context"][ticker] = to_float_list(close)
            payload["contextNames"][ticker] = CONTEXT_NAMES.get(ticker, ticker)

    output = Path(args.output)
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(json.dumps(payload, indent=2), encoding="utf-8")
    print(
        f"Wrote {len(payload['dates'])} rows, {len(tickers)} assets, "
        f"{len(payload['context'])} context series to {output}"
    )


def select_ticker(history, ticker: str, ticker_count: int):
    if ticker_count == 1:
        return history
    if hasattr(history.columns, "get_level_values") and ticker in history.columns.get_level_values(0):
        return history[ticker]
    raise SystemExit(f"Ticker {ticker} not found in yfinance response.")


def select_column(frame, column: str, default=None):
    import pandas as pd

    if isinstance(frame, pd.Series):
        return frame
    if isinstance(frame.columns, pd.MultiIndex):
        for level in range(frame.columns.nlevels):
            if column in frame.columns.get_level_values(level):
                selected = frame.xs(column, axis=1, level=level)
                if isinstance(selected, pd.DataFrame):
                    return selected.iloc[:, 0]
                return selected
    if column in frame:
        selected = frame[column]
        if isinstance(selected, pd.DataFrame):
            return selected.iloc[:, 0]
        return selected
    if default is not None:
        return pd.Series(default, index=frame.index)
    raise SystemExit(f"Column {column} not found in yfinance response.")


def to_float_list(series):
    values = []
    for value in series.tolist():
        number = float(value)
        if not math.isfinite(number):
            raise SystemExit("Aligned data still contains a non-finite value.")
        values.append(round(number, 6))
    return values


def build_breadth_payload(price_series, ohlcv_series, dates, tickers):
    advancers = []
    decliners = []
    up_value = []
    down_value = []
    for row_index, date in enumerate(dates):
        up_count = 0
        down_count = 0
        up_total = 0.0
        down_total = 0.0
        for ticker in tickers:
            adjusted = price_series[ticker].reindex(dates)
            if row_index == 0:
                continue
            prev_price = float(adjusted.iloc[row_index - 1])
            current_price = float(adjusted.iloc[row_index])
            if prev_price <= 0 or not math.isfinite(prev_price) or not math.isfinite(current_price):
                continue
            close = float(ohlcv_series[ticker]["close"].reindex(dates).iloc[row_index])
            volume = float(ohlcv_series[ticker]["volume"].reindex(dates).iloc[row_index])
            traded_value = close * volume if math.isfinite(close) and math.isfinite(volume) else 0.0
            if current_price > prev_price:
                up_count += 1
                up_total += traded_value
            elif current_price < prev_price:
                down_count += 1
                down_total += traded_value
        advancers.append(float(up_count))
        decliners.append(float(down_count))
        up_value.append(round(up_total, 4))
        down_value.append(round(down_total, 4))
    return {
        "advancers": advancers,
        "decliners": decliners,
        "upVolume": up_value,
        "downVolume": down_value,
        "source": "derived_from_loaded_etf_traded_value",
    }


if __name__ == "__main__":
    main()
