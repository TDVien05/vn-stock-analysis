// Command ai-eval runs the fixed eval set of the insight AI feature (docs/AI_QUALITY.md Q4) so a prompt or
// model change can be measured.
//
// Without -live nothing is sent anywhere: it lists the cases and the size of each prompt. With -live it
// calls the chat model from LLM_* env (OPENROUTER_API_KEY, LLM_MODEL_CHAT, ...), which costs money.
//
//	go run ./cmd/ai-eval
//	set -a && . ./.env && set +a && go run ./cmd/ai-eval -live -out eval.json
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"stock-analysis/backend/internal/bootstrap"
	insight "stock-analysis/backend/internal/insight/application"
	"stock-analysis/backend/internal/insight/port/out"
	"stock-analysis/backend/internal/platform/config"
)

// dryChat answers every call with the same short text; it only lets the real service build its prompts.
type dryChat struct{}

func (dryChat) Configured() bool { return true }
func (dryChat) Complete(context.Context, string, string) (out.Reply, error) {
	return out.Reply{Text: "Tổng quan\nChưa có nhận định.", Model: "dry-run"}, nil
}

func main() {
	live := flag.Bool("live", false, "call the real chat model from env (costs money); without it nothing is sent")
	outFile := flag.String("out", "", "write the results as JSON to this file; with -live it holds the model's answers")
	only := flag.String("case", "", "run only the case with this name")
	flag.Parse()

	cases := insight.EvalCases()
	if *only != "" {
		cases = filter(cases, *only)
		if len(cases) == 0 {
			fail(fmt.Errorf("no case named %q", *only))
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	if !*live {
		res := insight.RunEval(ctx, dryChat{}, slog.New(slog.NewTextHandler(io.Discard, nil)), cases)
		w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "CASE\tKIND\tSTYLE\tMARGIN\tLOCALE\tVERDICT\tBARS\tINDEX\tPROMPT RUNES")
		for i, c := range cases {
			fmt.Fprintf(w, "%s\t%s\t%s\t%v\t%s\t%v\t%d\t%v\t%d\n", c.Name, c.Kind, c.Style, c.Margin, c.Locale, c.Verdict,
				len(c.Candles), len(c.Index) > 0, res[i].PromptRunes)
		}
		w.Flush()
		fmt.Println("\nDry run: nothing was sent to any model. Use -live to measure a model.")
		return
	}

	llm, err := config.LoadLLM()
	if err != nil {
		fail(err)
	}
	chat, err := bootstrap.NewInsightChat(llm)
	if err != nil {
		fail(err)
	}
	if !chat.Configured() {
		fail(fmt.Errorf("the chat model is not configured: set OPENROUTER_API_KEY and LLM_MODEL_CHAT"))
	}
	fmt.Printf("prompt %s, model %s, %d cases\n\n", insight.PromptVersion, llm.ModelChat, len(cases))
	res := insight.RunEval(ctx, chat, slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError})), cases)
	sum := insight.Summarize(res)
	printResults(res, sum)
	if *outFile != "" {
		b, err := json.MarshalIndent(map[string]any{
			"promptVersion": insight.PromptVersion, "model": llm.ModelChat, "summary": sum, "results": res,
		}, "", " ")
		if err == nil {
			err = os.WriteFile(*outFile, b, 0o600)
		}
		if err != nil {
			fail(err)
		}
		fmt.Println("results (with the model's answers) written to", *outFile)
	}
}

func filter(cases []insight.EvalCase, name string) []insight.EvalCase {
	var l []insight.EvalCase
	for _, c := range cases {
		if c.Name == name {
			l = append(l, c)
		}
	}
	return l
}

func printResults(res []insight.EvalResult, s insight.EvalSummary) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "CASE\tCALLS\tERROR\tGUARD\tNUMS\tBAD\tDROPPED\tMISSING\tVERDICT\tTOKENS\tCOST")
	for _, r := range res {
		fmt.Fprintf(w, "%s\t%d\t%s\t%v\t%d\t%d\t%d\t%s\t%s\t%d/%d\t$%.4f\n", r.Name, r.Calls, dash(r.ErrCode), r.GuardTripped,
			r.Checked, r.Unsupported, r.Dropped, dash(strings.Join(r.MissingHead, "; ")), dash(r.Verdict), r.PromptTokens, r.OutputTokens, r.CostUSD)
	}
	w.Flush()
	pc := func(x float64) string { return fmt.Sprintf("%.1f%%", 100*x) }
	fmt.Printf("\nnumber fidelity (first answers): %s (%d of %d numbers unsupported)\n", pc(s.Fidelity), s.NumbersUnsupported, s.NumbersChecked)
	fmt.Printf("guard trip rate: %s (%d)   retry rate: %s (%d)   errors: %s (%d of %d)\n", pc(s.GuardRate), s.GuardTrips, pc(s.RetryRate), s.Retries, pc(s.ErrorRate), s.Errors, s.Cases)
	fmt.Printf("parts dropped: %d   verdicts replaced by insufficient: %d of %d   thin-data cases insufficient: %d of %d\n", s.Dropped, s.VerdictReplaced, s.VerdictCases, s.ThinInsufficient, s.ThinCases)
	fmt.Printf("average per case: %.0f prompt + %.0f completion tokens, $%.4f (total $%.4f)\n", s.AvgPromptTokens, s.AvgOutputTokens, s.AvgCostUSD, s.TotalCostUSD)
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func fail(err error) { fmt.Fprintln(os.Stderr, "error:", err); os.Exit(1) }
