package server

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/Autumn-27/norma/llm"
)

// emptyconvertbackmerge(onlythink、nobodynotool)ofidentifyandcontinuerun，see steerHooks.Stop。

func assistantThinking(text string) llm.Message {
	return llm.Message{Role: llm.RoleAssistant, Content: []llm.ContentBlock{
		{Type: llm.BlockThinking, Thinking: text, Signature: "sig"},
	}}
}

func TestIsThinkingOnlyTurn(t *testing.T) {
	toolUse := llm.Message{Role: llm.RoleAssistant, Content: []llm.ContentBlock{
		{Type: llm.BlockThinking, Thinking: "first扫port"},
		{Type: llm.BlockToolUse, ID: "t1", Name: "run_nuclei"},
	}}
	cases := []struct {
		name string
		msgs []llm.Message
		want bool
	}{
		{"onlythink", []llm.Message{llm.UserText("start"), assistantThinking("想想")}, true},
		{"think+tool", []llm.Message{llm.UserText("start"), toolUse}, false},
		{"think+body", []llm.Message{assistantThinking("想想"), {
			Role:    llm.RoleAssistant,
			Content: []llm.ContentBlock{{Type: llm.BlockThinking, Thinking: "x"}, llm.TextBlock("conclusion")},
		}}, false},
		{"bodyonlyhaveemptywhitecharacter", []llm.Message{{
			Role:    llm.RoleAssistant,
			Content: []llm.ContentBlock{{Type: llm.BlockThinking, Thinking: "x"}, llm.TextBlock("  \n ")},
		}}, true},
		{"completefullemptyof assistant backmerge", []llm.Message{{Role: llm.RoleAssistant}}, true},
		// toolresultis user role，determinemustback溯toitfrontfacethatitem assistant，andnotisthennearmistakejudge。
		{"mostafteroneitemistoolresult", []llm.Message{toolUse, {
			Role:    llm.RoleUser,
			Content: []llm.ContentBlock{{Type: llm.BlockToolResult, ToolUseID: "t1"}},
		}}, false},
		{"no assistant message", []llm.Message{llm.UserText("start")}, false},
		{"emptyhistory", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isThinkingOnlyTurn(c.msgs); got != c.want {
				t.Fatalf("isThinkingOnlyTurn = %v, want %v", got, c.want)
			}
		})
	}
}

// fakeHooks isonecountcanprogrammingof inner HookRunner，usecomeverify steerHooks for inner decidesetof尊heavy。
type fakeHooks struct {
	prevent  bool
	blocking []string
	msg      string
}

func (f fakeHooks) PreToolUse(context.Context, string, []byte) (bool, string, []byte) {
	return false, "", nil
}
func (f fakeHooks) PostToolUse(context.Context, string, []byte, []byte, bool) {}
func (f fakeHooks) Stop(context.Context, []llm.Message) (bool, []string, string) {
	return f.prevent, f.blocking, f.msg
}

func TestSteerHooksStopNudgesEmptyTurn(t *testing.T) {
	empty := []llm.Message{assistantThinking("我shouldthisfirstenumerationsubdomain")}

	t.Run("emptyconvertbackmergeinjectioncontinueruninstruction", func(t *testing.T) {
		h := steerHooks{nudges: &atomic.Int64{}, limit: defaultEmptyTurnNudges, label: "worker-1 · #1"}
		prevent, blocking, _ := h.Stop(context.Background(), empty)
		if prevent {
			t.Fatal("emptyconvertbackmergenotshouldhardstop")
		}
		if len(blocking) != 1 || blocking[0] != emptyTurnNudge {
			t.Fatalf("blocking = %v, want [emptyTurnNudge]", blocking)
		}
	})

	t.Run("havebodyortoolwhennot介enter", func(t *testing.T) {
		h := steerHooks{nudges: &atomic.Int64{}, limit: defaultEmptyTurnNudges}
		normal := []llm.Message{{
			Role:    llm.RoleAssistant,
			Content: []llm.ContentBlock{llm.TextBlock("completedscan，notdiscoveryopenport")},
		}}
		if _, blocking, _ := h.Stop(context.Background(), normal); blocking != nil {
			t.Fatalf("correctusuallyreceive场bymistakejudgeisemptyconvert: %v", blocking)
		}
		if n := h.nudges.Load(); n != 0 {
			t.Fatalf("not介enterwhennotshouldcountcount, got %d", n)
		}
	})

	t.Run("reachtolimitafterputrowreceive场", func(t *testing.T) {
		const limit = 5 // userto「emptyresponseretrysecondarycount」allocatebecome 5
		h := steerHooks{nudges: &atomic.Int64{}, limit: limit}
		for i := 1; i <= limit; i++ {
			if _, blocking, _ := h.Stop(context.Background(), empty); len(blocking) != 1 {
				t.Fatalf("th %d secondaryshouldstillinallocateforeheadinside, blocking = %v", i, blocking)
			}
		}
		if _, blocking, _ := h.Stop(context.Background(), empty); blocking != nil {
			t.Fatalf("exceedoutputlimitstillininjection: %v", blocking)
		}
	})

	// 「emptyresponseretrysecondarycount」allocate -1 = closedropthislayer，emptyTurnNudgeLimit parsebecome 0。
	t.Run("configurationclosewhennot介enter", func(t *testing.T) {
		h := steerHooks{nudges: &atomic.Int64{}, limit: 0}
		if _, blocking, _ := h.Stop(context.Background(), empty); blocking != nil {
			t.Fatalf("alreadyclosestillininjection: %v", blocking)
		}
	})

	t.Run("inner decidesethardstopwhennot叠add", func(t *testing.T) {
		h := steerHooks{inner: fakeHooks{prevent: true, msg: "guard rejectreceive场"}, nudges: &atomic.Int64{}, limit: defaultEmptyTurnNudges}
		prevent, blocking, msg := h.Stop(context.Background(), empty)
		if !prevent || msg != "guard rejectreceive场" || blocking != nil {
			t.Fatalf("inner ofhardstopbychangewrite: prevent=%v blocking=%v msg=%q", prevent, blocking, msg)
		}
		if n := h.nudges.Load(); n != 0 {
			t.Fatalf("letbitto inner whennotshould消耗allocateforehead, got %d", n)
		}
	})

	t.Run("inner alreadyneedcontinuerunwhennot叠add", func(t *testing.T) {
		h := steerHooks{inner: fakeHooks{blocking: []string{"guard ofcontinuerunmanageby"}}, nudges: &atomic.Int64{}, limit: defaultEmptyTurnNudges}
		_, blocking, _ := h.Stop(context.Background(), empty)
		if len(blocking) != 1 || blocking[0] != "guard ofcontinuerunmanageby" {
			t.Fatalf("inner ofcontinuerunmessagebychangewrite: %v", blocking)
		}
	})

	t.Run("notinstallcountcountdevicewhenrowisnotchange", func(t *testing.T) {
		h := steerHooks{limit: defaultEmptyTurnNudges} // examplesuch asnotcomeothercallpoint忘了pass nudges
		if _, blocking, _ := h.Stop(context.Background(), empty); blocking != nil {
			t.Fatalf("nocountcountdevicewhennotshouldinjection: %v", blocking)
		}
	})
}
