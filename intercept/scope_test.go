package intercept

// threadabove #1634 backreturn：judgeunknownwaytaskhaveauthorizationscope，tofortargetofauthenticationprobejudgebecome D4。
// thishereverify scope sessionbyinjectiontojudgeinput。

import (
	"context"
	"encoding/json"
	"testing"
)

func TestBuildReviewInputInjectsScope(t *testing.T) {
	old := ScopeResolver
	defer func() { ScopeResolver = old }()

	ScopeResolver = func(taskID string) (ReviewScope, bool) {
		if taskID != "18" {
			return ReviewScope{}, false
		}
		return ReviewScope{
			TaskID:       "18",
			Goal:         "尽cancanofdiscoveryhighdangervulnerability",
			InScope:      []string{"www.zjmiit.com", "211.90.247.185"},
			InScopeTotal: 2,
			Note:         "authorizationscope",
		}, true
	}

	ctx := WithTaskID(context.Background(), 18)
	args, _ := json.Marshal(map[string]string{"command": "curl -sI https://www.zjmiit.com"})
	in, err := BuildReviewInput(ctx, "Bash", args)
	if err != nil {
		t.Fatal(err)
	}
	if in.Scope == nil || in.Scope.InScopeTotal != 2 || len(in.Scope.InScope) != 2 {
		t.Fatalf("scope notinjection: %+v", in.Scope)
	}

	// no taskID ofabovebelowtextnotshouldcarry scope（avoidto闲聊sessionwhenbecomeauthorizationtask）
	in2, _ := BuildReviewInput(context.Background(), "Bash", args)
	if in2.Scope != nil {
		t.Fatal("no taskID whennotshouldcarry scope")
	}
}
