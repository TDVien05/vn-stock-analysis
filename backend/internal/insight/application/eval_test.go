package application

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"testing"

	"stock-analysis/backend/internal/insight/domain"
)

func runOne(t *testing.T, c EvalCase, answers ...string) EvalResult {
	t.Helper()
	chat := &fakeChat{configured: true, answers: answers}
	return RunEval(context.Background(), chat, slog.New(slog.NewTextHandler(io.Discard, nil)), []EvalCase{c})[0]
}

func caseNamed(t *testing.T, name string) EvalCase {
	t.Helper()
	for _, c := range EvalCases() {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no case %s", name)
	return EvalCase{}
}

func TestEvalCasesAreValidAndRun(t *testing.T) {
	cases := EvalCases()
	if len(cases) < 10 || len(cases) > 12 {
		t.Fatalf("%d cases", len(cases))
	}
	for _, c := range cases {
		if _, err := domain.NormalizeSymbol(c.Name); err != nil {
			t.Errorf("%s: %v", c.Name, err)
		}
		if domain.ComputeTechnical(c.Candles) == nil {
			t.Errorf("%s: no technicals", c.Name)
		}
	}
	for _, r := range RunEval(context.Background(), &fakeChat{configured: true, answers: []string{"Tổng quan\nxin chào"}}, slog.New(slog.NewTextHandler(io.Discard, nil)), cases) {
		if r.Calls == 0 || r.PromptRunes == 0 || r.ErrCode == "no_data" || r.ErrCode == "error" {
			t.Errorf("%s did not run: %+v", r.Name, r)
		}
	}
}

// rsiAnswer is a reading whose only number is the case's own RSI14.
func rsiAnswer(t *testing.T, c EvalCase) string {
	t.Helper()
	for _, f := range domain.Facts(domain.ComputeTechnical(c.Candles)) {
		if f.Name == "rsi14" && f.Value != nil {
			return fmt.Sprintf("Tổng quan\nRSI14 là %.1f.", domain.Round(*f.Value, f.Decimals))
		}
	}
	t.Fatal("no rsi14")
	return ""
}

func TestEvalCountsSupportedAndInventedNumbers(t *testing.T) {
	c := caseNamed(t, "EVAL1")
	good := runOne(t, c, rsiAnswer(t, c))
	if good.Calls != 1 || good.Checked == 0 || good.Unsupported != 0 || good.GuardTripped {
		t.Fatalf("%+v", good)
	}
	if s := Summarize([]EvalResult{good}); s.Fidelity != 1 || s.RetryRate != 0 {
		t.Fatalf("%+v", s)
	}
	bad := runOne(t, c, "Tổng quan\nDoanh thu tăng 25%.")
	if bad.Unsupported != 1 || bad.Calls != 2 {
		t.Fatalf("%+v", bad)
	}
	if s := Summarize([]EvalResult{bad}); s.Fidelity != 0 || s.RetryRate != 1 || s.Dropped == 0 {
		t.Fatalf("%+v", s)
	}
}

func TestEvalAdviceCountsAsGuardTrip(t *testing.T) {
	c := caseNamed(t, "EVAL1")
	r := runOne(t, c, "Tổng quan\nBạn nên mua mã này.", rsiAnswer(t, c))
	if !r.GuardTripped || r.Calls != 2 || r.ErrCode != "" {
		t.Fatalf("%+v", r)
	}
	if s := Summarize([]EvalResult{r}); s.GuardTrips != 1 || s.GuardRate != 1 {
		t.Fatalf("%+v", s)
	}
	// Advice twice: the case fails but is reported, not fatal.
	r = runOne(t, c, "Bạn nên mua mã này.")
	if r.ErrCode != "advice" || r.Answer != "" {
		t.Fatalf("%+v", r)
	}
}

func TestEvalShortHistoryVerdictIsInsufficient(t *testing.T) {
	c := caseNamed(t, "EVAL5")
	// No section the answer gives holds up, so the conclusion is replaced.
	r := runOne(t, c, "Tổng quan\nKhông có gì.\nKết luận\nNên mua\n- RSI14 là 99.9\n- ADX14 là 88.8")
	if r.Verdict != string(domain.VerdictInsufficient) || r.FirstVerdict != string(domain.VerdictBuy) {
		t.Fatalf("%+v", r)
	}
	s := Summarize([]EvalResult{r})
	if s.ThinCases != 1 || s.ThinInsufficient != 1 || s.VerdictReplaced != 1 {
		t.Fatalf("%+v", s)
	}
	if m := missingHeadings(r.Answer, sections("vi", false, true)); len(m) == 0 {
		t.Fatal("headings the answer lacks should be listed")
	}
}

func TestMissingHeadingsIgnoresMarkdown(t *testing.T) {
	if m := missingHeadings("## Overview\n**Risks**:", []string{"Overview", "Risks", "Technicals"}); len(m) != 1 || m[0] != "Technicals" {
		t.Fatal(m)
	}
}

func TestEvalAcceptsTheIndexComparison(t *testing.T) {
	c := EvalCases()[8] // a question, with index history
	tech := domain.ComputeTechnical(c.Candles)
	tech.CompareIndex(c.Candles, c.Index)
	r := EvalResult{}
	judgeFirst(&r, c, "vi", fmt.Sprintf("So với VN-Index trong 20 phiên: %.1f điểm phần trăm.", *tech.VsIndex20))
	if r.Checked != 1 || r.Unsupported != 0 {
		t.Fatalf("checked %d, unsupported %d", r.Checked, r.Unsupported)
	}
}
