package server

// feishu_ws.go — Feishulongconnectioncustomerend（SDK ws）：intranetreceivecardbuttoncallback。
// outputstation WebSocket connect open.feishu.cn，no need topublicnetaddress/domain/certificate。
// onlyin feishu_app configurationenablewhenstart；configurationisemptythencompletefullnotconnect（zeroopen销）。

import (
	"context"
	"fmt"
	"log"

	"github.com/larksuite/oapi-sdk-go/v3/event/dispatcher"
	"github.com/larksuite/oapi-sdk-go/v3/event/dispatcher/callback"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	larkws "github.com/larksuite/oapi-sdk-go/v3/ws"
)

// StartFeishuWS startlongconnection。configurationchangebyprocessheavystarttake effect（configurationpagesaveafterprompt）。
func (s *Server) StartFeishuWS(ctx context.Context) {
	cfg := s.loadFeishuAppConfig()
	if !cfg.Enabled || cfg.AppID == "" || cfg.AppSecret == "" {
		return
	}
	feishuApp.mu.Lock()
	feishuApp.cfg = cfg
	feishuApp.mu.Unlock()

	// cardbuttoncallback：thengroundupdatecard（buttonareareplaceswitchisresulttextthis）+ Toast prompt。
	handler := dispatcher.NewEventDispatcher("", "")
	handler.OnP2CardActionTrigger(func(ctx context.Context, e *callback.CardActionTriggerEvent) (*callback.CardActionTriggerResponse, error) {
		if e == nil || e.Event == nil || e.Event.Action == nil {
			return nil, nil
		}
		result := s.handleFeishuCardAction(e.Event.Action.Value)
		operator := ""
		if e.Event.Operator != nil && len(e.Event.Operator.OpenID) >= 8 {
			operator = "\noperationperson：`" + e.Event.Operator.OpenID[:12] + "…`"
		}
		log.Printf("[feishu-ws] cardapproval: %s", result)
		return &callback.CardActionTriggerResponse{
			Toast: &callback.Toast{Type: "info", Content: result},
			Card: &callback.Card{
				Type: "raw",
				Data: map[string]any{
					"config": map[string]any{"wide_screen_mode": true},
					"header": map[string]any{
						"title":    map[string]any{"tag": "plain_text", "content": "⏸ operationwaitapproval · processed"},
						"template": "grey",
					},
					"elements": []any{
						map[string]any{"tag": "div", "text": map[string]any{"tag": "lark_md", "content": result + operator}},
					},
				},
			},
		}, nil
	})

	// messagereceive（onlyisget open_id onesecondaryabilityconfiguration：usertoshouldusesenditemmessage，loghitoutputafterfillenterconfiguration）
	handler.OnP2MessageReceiveV1(func(ctx context.Context, e *larkim.P2MessageReceiveV1) error {
		if e != nil && e.Event != nil && e.Event.Sender != nil && e.Event.Sender.SenderId != nil {
			oid := e.Event.Sender.SenderId.OpenId
			log.Printf("[feishu-ws] receivetomessage，sendone open_id: %s（fillenter feishu_app.notify_user_ids afterheavystarttake effect）", deref(oid))
		}
		return nil
	})

	cli := larkws.NewClient(cfg.AppID, cfg.AppSecret,
		larkws.WithEventHandler(handler),
		larkws.WithAutoReconnect(true),
	)
	go func() {
		if err := cli.Start(ctx); err != nil {
			log.Printf("[feishu-ws] longconnectionexitoutput: %v", err)
		}
	}()
	log.Printf("[feishu-ws] Feishulongconnectionalreadystart（app %s…，cardbuttonapprovalthen绪）", fmt.Sprintf("%.10s", cfg.AppID))
}

// deref characterstringpointersafefullgetvalue。
func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
