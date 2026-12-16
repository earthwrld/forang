package server

// llm_generate.go — platforminside AI generateenterport（bypass antiviruschangeshape / webshell generate）。
// repeatuseplatform LLM configurationchain：ActiveProfile → providerForProfile → streamingrepairfull。

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Autumn-27/norma/llm"
)

// llmGenProfileID getuseatgenerateof LLM profile（canexplicitpointset，defaultactivateconfiguration）。
func (s *Server) llmGenProfileID(requested int64) int64 {
	if requested > 0 {
		return requested
	}
	if p, err := s.m.pg.ActiveProfile(); err == nil && p != nil {
		return p.ID
	}
	return 0
}

// llmGenerate onesecondaryabilitygenerate（carrycode围bar剥离）。maxTokens byartifactbody积tosufficient。
func (s *Server) llmGenerate(ctx context.Context, profileID int64, system, user string, maxTokens int) (string, error) {
	pid := s.llmGenProfileID(profileID)
	if pid == 0 {
		return "", fmt.Errorf("notconfigurationcanuseofgeneratemodel（platformsettingshereactivateonecount LLM configuration）")
	}
	// 池failuretransfer：default/pointset profile emptyresponseorerrorwhenby池smoothsequencecutbelowonecount
	// （realtest glm anthropic longcodegenerate偶sendemptyflow，qwen canuse——webshell/changeshapetotaluse）。
	ids := []int64{pid}
	if pool, perr := s.m.pg.PoolProfiles(); perr == nil {
		for _, p := range pool {
			if p.ID != pid {
				ids = append(ids, p.ID)
			}
		}
	}
	var lastErr error
	for _, id := range ids {
		text, err := s.llmGenerateOne(ctx, id, system, user, maxTokens)
		if err == nil && text != "" {
			return text, nil
		}
		if err != nil {
			lastErr = err
			log.Printf("[llm] generate profile %d failed，attempt池transfer: %v", id, err)
		} else {
			log.Printf("[llm] generate profile %d emptyresponse，attempt池transfer", id)
		}
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", fmt.Errorf("LLM generateemptyresponse（all候select profile）")
}

// llmGenerateOne single profile generate（original llmGenerate mainbody）。
func (s *Server) llmGenerateOne(ctx context.Context, pid int64, system, user string, maxTokens int) (string, error) {
	prov, _, ok := s.providerForProfile(pid)
	if !ok {
		return "", fmt.Errorf("generatemodel profile %d notcanuse", pid)
	}
	// hard墙钟fallback：norma qwen/openai compatiblelayerfornofirstpackage/longoutputflowcancannoview ctx timeout
	// （realtest骨架changeshaperequesthang 6 hour+）——goroutine produceoutput + select doublepassway，墙钟topoint
	// immediatelyreturnerror，hang死offlow goroutine by GC self然backreceive（connectionbyserviceend/netclosebreakopen）。
	type genResult struct {
		text string
		err  error
	}
	done := make(chan genResult, 1)
	go func() {
		req := llm.CompletionRequest{
			System:    []string{system},
			Messages:  []llm.Message{llm.UserText(user)},
			MaxTokens: maxTokens,
		}
		var sb strings.Builder
		for ev, err := range prov.Stream(ctx, req) {
			if err != nil {
				done <- genResult{"", err}
				return
			}
			if ev.Type == llm.SETextDelta {
				sb.WriteString(ev.Text)
			}
		}
		done <- genResult{strings.TrimSpace(stripCodeFence(sb.String())), nil}
	}()
	wall := 4 * time.Minute // AI webshell ~1min；bypass antivirus骨架changeshape ~1min；8min iswidelimit
	select {
	case r := <-done:
		return r.text, r.err
	case <-time.After(wall):
		return "", fmt.Errorf("LLM generateexceedhard墙钟 %s（streamingnoresponse/hang死）", wall)
	}
}

// stripCodeFence 剥 ```go / ```php etc围bar。
func stripCodeFence(text string) string {
	t := strings.TrimSpace(text)
	if !strings.HasPrefix(t, "```") {
		return t
	}
	if i := strings.Index(t, "\n"); i > 0 {
		t = t[i+1:]
	} else {
		return t
	}
	if j := strings.LastIndex(t, "```"); j >= 0 {
		t = t[:j]
	}
	return strings.TrimSpace(t)
}
