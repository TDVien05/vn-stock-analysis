package dnse

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/websocket"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

// Market-data WebSocket, per developers.dnse.com.vn/docs/guide/market-data/connect and the official
// SDK (python/dnse/websocket): connect to /v1/stream?encoding=json, read "welcome", send "auth"
// (HMAC-SHA256 hex over "key:timestamp:nonce"), then "subscribe". The server pings every ~3 minutes
// (reply {"action":"pong"} within 60s), closes a connection after 8 hours, and allows up to 10
// connections and 200 streams per user. We use one connection.

const (
	heartbeatEvery = 25 * time.Second // client ping, same as the official SDK
	readIdleLimit  = 5 * time.Minute  // server pings every ~3 min; silence beyond this means a dead link
	maxBackoff     = 60 * time.Second
	stableAfter    = time.Minute // a session this long resets the backoff
	// A burst of watchlist changes becomes one subscribe/unsubscribe round.
	resubDebounce = 2 * time.Second
)

// Streamer implements out.MarketStream.
type Streamer struct {
	cfg Config
	log *slog.Logger
	now func() time.Time

	mu      sync.Mutex
	symbols []string      // stocks to receive; changed at runtime by SetSymbols
	set     bool          // symbols was set (by SetSymbols or the first Run)
	changed chan struct{} // wakes the live session after SetSymbols
}

var _ out.MarketStream = (*Streamer)(nil)

// NewStreamer validates the config and returns the realtime client.
func NewStreamer(cfg Config, log *slog.Logger) (*Streamer, error) {
	if err := cfg.normalize(); err != nil {
		return nil, err
	}
	if err := cfg.RequireCredentials(); err != nil {
		return nil, err
	}
	if cfg.ProxyURL != "" {
		// Not silently bypassed: DNSE may require a fixed route, so fail instead of connecting directly.
		return nil, errors.New("DNSE_PROXY_URL is not supported for the streaming connection yet")
	}
	return &Streamer{cfg: cfg, log: log, now: time.Now, changed: make(chan struct{}, 1)}, nil
}

// SetSymbols changes the stocks the stream receives. A live session subscribes and unsubscribes the
// difference after a short debounce; a new session (reconnect, 8-hour expiry) starts from this list.
func (s *Streamer) SetSymbols(symbols []string) {
	s.mu.Lock()
	if s.set && slices.Equal(s.symbols, symbols) {
		s.mu.Unlock()
		return
	}
	s.symbols, s.set = slices.Clone(symbols), true
	s.mu.Unlock()
	select {
	case s.changed <- struct{}{}:
	default:
	}
}

func (s *Streamer) currentSymbols() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.symbols)
}

// Run implements out.MarketStream. It only returns when ctx is cancelled.
func (s *Streamer) Run(ctx context.Context, spec market.StreamSpec, handle func(market.Event)) error {
	s.mu.Lock()
	if !s.set { // SetSymbols may already have run
		s.symbols, s.set = slices.Clone(spec.Symbols), true
	}
	s.mu.Unlock()
	attempt := 0
	for ctx.Err() == nil {
		start := s.now()
		err := s.session(ctx, spec, handle)
		if ctx.Err() != nil {
			return nil
		}
		if s.now().Sub(start) >= stableAfter {
			attempt = 0
		}
		wait := backoffFor(attempt)
		attempt++
		s.log.Warn("dnse stream disconnected", "reason", reasonOf(err), "retry_in", wait, "attempt", attempt)
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return nil
		}
	}
	return nil
}

func backoffFor(attempt int) time.Duration {
	if attempt > 6 {
		attempt = 6
	}
	base := min(time.Duration(1<<attempt)*time.Second, maxBackoff)
	return base/2 + rand.N(base/2+1)
}

// reasonOf logs the kind of failure only (no URLs, no payloads).
func reasonOf(err error) string {
	switch {
	case err == nil:
		return "closed"
	case errors.Is(err, errExpired):
		return "connection_expired"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	default:
		var ne net.Error
		if errors.As(err, &ne) {
			return "network"
		}
		return err.Error()
	}
}

var errExpired = errors.New("connection expired")

type control struct {
	Action  string `json:"action"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (s *Streamer) session(ctx context.Context, spec market.StreamSpec, handle func(market.Event)) error {
	u, err := url.Parse(s.cfg.WSURL)
	if err != nil {
		return err
	}
	u.Path, u.RawQuery = "/v1/stream", "encoding=json"
	host := u.Hostname()
	port := u.Port()
	if port == "" {
		port = "443"
	}

	pool, err := loadRootCAs(s.cfg.CAFile)
	if err != nil {
		return err
	}
	dialer := &tls.Dialer{
		NetDialer: &net.Dialer{Timeout: s.cfg.Timeout},
		Config:    &tls.Config{MinVersion: tls.VersionTLS12, ServerName: host, RootCAs: pool},
	}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, port))
	if err != nil {
		return fmt.Errorf("dial: %w", scrub(err))
	}
	_ = conn.SetDeadline(s.now().Add(s.cfg.Timeout)) // bounds the websocket handshake
	wcfg, err := websocket.NewConfig(u.String(), "https://"+host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	ws, err := websocket.NewClient(wcfg, conn)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("handshake: %w", err)
	}
	defer ws.Close()
	_ = conn.SetDeadline(time.Time{})
	s.log.Info("dnse stream connected", "host", host)

	// Closing the socket on cancel unblocks the read loop.
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			_ = ws.Close()
		case <-done:
		}
	}()

	var wmu sync.Mutex
	send := func(v any) error {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		wmu.Lock()
		defer wmu.Unlock()
		_ = ws.SetWriteDeadline(s.now().Add(10 * time.Second))
		return websocket.Message.Send(ws, string(b))
	}
	recv := func() ([]byte, error) {
		var b []byte
		_ = ws.SetReadDeadline(s.now().Add(readIdleLimit))
		err := websocket.Message.Receive(ws, &b)
		return b, err
	}

	// 1. welcome  2. auth  3. auth_success
	first, err := recv()
	if err != nil {
		return err
	}
	var c control
	if json.Unmarshal(first, &c) != nil || c.Action != "welcome" {
		return errors.New("expected welcome message")
	}
	if err := send(s.authMessage()); err != nil {
		return err
	}
	for authed := false; !authed; {
		b, err := recv()
		if err != nil {
			return err
		}
		c = control{}
		_ = json.Unmarshal(b, &c)
		switch c.Action {
		case "auth_success":
			authed = true
		case "error":
			return fmt.Errorf("auth rejected: %s", c.Code) // code only, never the message body
		}
	}
	s.log.Info("dnse stream authenticated")

	spec.Symbols = s.currentSymbols() // may have changed since Run started
	if err := send(subscribeMessage(spec)); err != nil {
		return err
	}
	s.log.Info("dnse stream subscribed", "stocks", len(spec.Symbols), "indices", len(spec.Indices))

	// Applies SetSymbols changes to the live connection.
	go func() {
		subscribed := slices.Clone(spec.Symbols)
		var debounce <-chan time.Time
		for {
			select {
			case <-s.changed:
				if debounce == nil {
					debounce = time.After(resubDebounce)
				}
			case <-debounce:
				debounce = nil
				next := s.currentSymbols()
				msgs := diffMessages(spec, subscribed, next)
				for _, m := range msgs {
					if send(m) != nil {
						return // the read loop sees the broken link and reconnects with the current list
					}
				}
				if len(msgs) > 0 {
					s.log.Info("dnse stream symbols changed", "stocks", len(next), "added", len(addedOf(subscribed, next)), "removed", len(addedOf(next, subscribed)))
				}
				subscribed = next
			case <-done:
				return
			}
		}
	}()

	go func() {
		t := time.NewTicker(heartbeatEvery)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				if send(map[string]string{"action": "ping"}) != nil {
					return
				}
			case <-done:
				return
			}
		}
	}()

	for {
		b, err := recv()
		if err != nil {
			return err
		}
		c = control{}
		_ = json.Unmarshal(b, &c)
		switch c.Action {
		case "ping":
			if err := send(map[string]string{"action": "pong"}); err != nil {
				return err
			}
		case "pong", "subscribed", "unsubscribed", "welcome", "auth_success":
		case "connection_expired":
			return errExpired
		case "error":
			s.log.Warn("dnse stream error message", "code", c.Code)
		default:
			if ev, ok := parseStreamMessage(b); ok {
				handle(ev)
			}
		}
	}
}

// authMessage signs "api_key:timestamp:nonce" (timestamp in Unix seconds, within ±5 minutes of the
// server; nonce in microseconds, never reused within 10 minutes, so it is new on every connect).
func (s *Streamer) authMessage() map[string]any {
	now := s.now()
	ts := strconv.FormatInt(now.Unix(), 10)
	nonce := strconv.FormatInt(now.UnixMicro(), 10)
	mac := hmac.New(sha256.New, []byte(s.cfg.APISecret))
	mac.Write([]byte(s.cfg.APIKey + ":" + ts + ":" + nonce))
	ti, _ := strconv.ParseInt(ts, 10, 64)
	return map[string]any{
		"action":    "auth",
		"api_key":   s.cfg.APIKey,
		"signature": hex.EncodeToString(mac.Sum(nil)),
		"timestamp": ti,
		"nonce":     nonce,
	}
}

type channelSub struct {
	Name    string   `json:"name"`
	Symbols []string `json:"symbols"`
}

func subscribeMessage(spec market.StreamSpec) map[string]any {
	chans := make([]channelSub, 0, len(spec.Indices)+3)
	for _, name := range spec.Indices {
		chans = append(chans, channelSub{Name: "market_index." + name + ".json", Symbols: []string{}})
	}
	if len(spec.Symbols) > 0 {
		chans = append(chans,
			channelSub{Name: "tick." + boardRoundLot + ".json", Symbols: spec.Symbols},
			channelSub{Name: "top_price." + boardRoundLot + ".json", Symbols: spec.Symbols})
	}
	if candleSymbols := append(append([]string{}, spec.Indices...), spec.Symbols...); spec.CandleResolution != "" && len(candleSymbols) > 0 {
		chans = append(chans, channelSub{Name: "ohlc." + spec.CandleResolution + ".json", Symbols: candleSymbols})
	}
	return map[string]any{"action": "subscribe", "channels": chans}
}

// addedOf returns the items of next that are not in prev.
func addedOf(prev, next []string) []string {
	var out []string
	for _, v := range next {
		if !slices.Contains(prev, v) {
			out = append(out, v)
		}
	}
	return out
}

// diffMessages builds the messages that move a live subscription from prev to next stocks.
// Removed symbols are unsubscribed. When any symbol was added, subscribe carries the full next list
// (not only the new ones), so the result is right whether DNSE adds to or replaces a channel's list.
func diffMessages(spec market.StreamSpec, prev, next []string) []map[string]any {
	removed, added := addedOf(next, prev), addedOf(prev, next)
	build := func(action string, syms []string) map[string]any {
		s := spec
		s.Symbols = syms
		m := subscribeMessage(s)
		m["action"] = action
		return m
	}
	var out []map[string]any
	if len(removed) > 0 {
		m := build("unsubscribe", removed)
		// Index channels stay subscribed: only the stock part is removed.
		m["channels"] = withoutIndexChannels(m["channels"].([]channelSub), spec.Indices)
		out = append(out, m)
	}
	if len(added) > 0 {
		out = append(out, build("subscribe", next))
	}
	return out
}

// withoutIndexChannels drops the market_index channels and the index symbols of the candle channel.
func withoutIndexChannels(chans []channelSub, indices []string) []channelSub {
	out := make([]channelSub, 0, len(chans))
	for _, c := range chans {
		if strings.HasPrefix(c.Name, "market_index.") {
			continue
		}
		if strings.HasPrefix(c.Name, "ohlc.") {
			var syms []string
			for _, s := range c.Symbols {
				if !slices.Contains(indices, s) {
					syms = append(syms, s)
				}
			}
			c.Symbols = syms
		}
		out = append(out, c)
	}
	return out
}

// Payload shapes from the docs samples. Data messages carry no channel name, so they are told apart
// by content (an "indexName" + "valueIndexes" means market_index; "symbol" + "resolution" + "open" means ohlc).
type wsIndex struct {
	IndexName string  `json:"indexName"`
	Value     float64 `json:"valueIndexes"`
	Prior     float64 `json:"priorValueIndexes"`
	Change    float64 `json:"changedValue"`
	Ratio     float64 `json:"changedRatio"`
	High      float64 `json:"highestValueIndexes"`
	Low       float64 `json:"lowestValueIndexes"`
	Volume    float64 `json:"totalVolumeTraded"`
	Amount    float64 `json:"grossTradeAmount"`
	Up        *int    `json:"fluctuationUpIssueCount"`
	Down      *int    `json:"fluctuationDownIssueCount"`
	Steady    *int    `json:"fluctuationSteadinessIssueCount"`
	Upper     *int    `json:"fluctuationUpperLimitIssueCount"`
	Lower     *int    `json:"fluctuationLowerLimitIssueCount"`
	MarketID  string  `json:"marketId"`
	Session   string  `json:"tradingSessionId"`
	Time      struct {
		Seconds int64 `json:"Seconds"`
		Nanos   int64 `json:"Nanos"`
	} `json:"transactTime"`
}

type wsOHLC struct {
	Time       int64       `json:"time"`
	Open       float64     `json:"open"`
	High       float64     `json:"high"`
	Low        float64     `json:"low"`
	Close      float64     `json:"close"`
	Volume     json.Number `json:"volume"` // a number, or a numeric string for derivatives
	Symbol     string      `json:"symbol"`
	Resolution string      `json:"resolution"`
	Type       string      `json:"type"`
}

func parseStreamMessage(raw []byte) (market.Event, bool) {
	var probe map[string]json.RawMessage
	if json.Unmarshal(raw, &probe) != nil {
		return market.Event{}, false
	}
	if _, ok := probe["indexName"]; ok {
		if _, ok := probe["valueIndexes"]; ok {
			return parseIndex(raw)
		}
	}
	if _, ok := probe["resolution"]; ok {
		if _, ok := probe["open"]; ok {
			return parseCandle(raw)
		}
	}
	if _, ok := probe["matchPrice"]; ok {
		return parseTick(raw)
	}
	if _, ok := probe["bid"]; ok {
		if _, ok := probe["offer"]; ok {
			return parseQuoteMsg(raw)
		}
	}
	return market.Event{}, false
}

func parseIndex(raw []byte) (market.Event, bool) {
	var m wsIndex
	if json.Unmarshal(raw, &m) != nil || m.IndexName == "" {
		return market.Event{}, false
	}
	n := func(p *int) int {
		if p == nil {
			return 0
		}
		return *p
	}
	snap := market.IndexSnapshot{
		Name: m.IndexName, MarketID: m.MarketID, TradingSessionID: m.Session,
		Value: m.Value, PriorValue: m.Prior, Change: m.Change, ChangePercent: m.Ratio,
		High: m.High, Low: m.Low, TotalVolume: int64(m.Volume), TotalValue: m.Amount,
		Advancers: n(m.Up), Decliners: n(m.Down), Unchanged: n(m.Steady),
		CeilingCount: n(m.Upper), FloorCount: n(m.Lower),
		Time: time.Unix(m.Time.Seconds, m.Time.Nanos).UTC(),
	}
	return market.Event{Kind: market.EventIndex, Index: &snap}, true
}

func parseCandle(raw []byte) (market.Event, bool) {
	var o wsOHLC
	if json.Unmarshal(raw, &o) != nil || o.Symbol == "" || (o.Type != "INDEX" && o.Type != "STOCK") {
		return market.Event{}, false // derivatives are not subscribed
	}
	vol, _ := o.Volume.Float64()
	return market.Event{Kind: market.EventCandle, Candle: &market.CandleUpdate{
		Type: o.Type, Symbol: o.Symbol, Resolution: o.Resolution,
		Candle: market.Candle{Time: time.Unix(o.Time, 0).UTC(), Open: o.Open, High: o.High, Low: o.Low, Close: o.Close, Volume: int64(vol)},
	}}, true
}

type wsTick struct {
	Symbol      string  `json:"symbol"`
	MatchPrice  float64 `json:"matchPrice"`
	MatchQtty   int64   `json:"matchQtty"`
	TotalVolume int64   `json:"totalVolumeTraded"`
	TotalValue  float64 `json:"grossTradeAmount"`
	High        float64 `json:"highestPrice"`
	Low         float64 `json:"lowestPrice"`
	Open        float64 `json:"openPrice"`
	Time        struct {
		Seconds int64 `json:"Seconds"`
		Nanos   int64 `json:"Nanos"`
	} `json:"time"`
}

func parseTick(raw []byte) (market.Event, bool) {
	var m wsTick
	if json.Unmarshal(raw, &m) != nil || m.Symbol == "" || m.MatchPrice <= 0 {
		return market.Event{}, false
	}
	at := time.Unix(m.Time.Seconds, m.Time.Nanos).UTC()
	return market.Event{Kind: market.EventTrade, Tick: &market.Tick{
		Stats: market.TradeStats{
			Symbol: m.Symbol, Price: m.MatchPrice, Quantity: shares(m.MatchQtty), TotalVolume: shares(m.TotalVolume),
			TotalValue: m.TotalValue, Open: m.Open, High: m.High, Low: m.Low, Time: at,
		},
		Trade: market.Trade{Time: at, Price: m.MatchPrice, Quantity: shares(m.MatchQtty)},
	}}, true
}

type wsQuote struct {
	Symbol     string      `json:"symbol"`
	Bid        []levelItem `json:"bid"`
	Offer      []levelItem `json:"offer"`
	TotalOffer int64       `json:"totalOfferQtty"`
	TotalBid   int64       `json:"totalBidQtty"`
	Time       struct {
		Seconds int64 `json:"Seconds"`
		Nanos   int64 `json:"Nanos"`
	} `json:"time"`
}

func parseQuoteMsg(raw []byte) (market.Event, bool) {
	var m wsQuote
	if json.Unmarshal(raw, &m) != nil || m.Symbol == "" {
		return market.Event{}, false
	}
	return market.Event{Kind: market.EventQuote, Quote: &market.Quote{
		Symbol: m.Symbol, Bids: levels(m.Bid), Offers: levels(m.Offer),
		TotalBid: shares(m.TotalBid), TotalOffer: shares(m.TotalOffer), Time: time.Unix(m.Time.Seconds, m.Time.Nanos).UTC(),
	}}, true
}
