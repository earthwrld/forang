package server

// notify_health.go — passknowchannel健康巡inspect：
//   each 6 hourforenablechannelsendoneitemprobe（轻volume：directrepeatuse「testmessage」delivery），resultwrite
//   notification_channels.health_ok/health_at/health_err。deliveryenginediscoverychannel
//   health_ok=false whennotdelivery（message滞keepqueuecolumnetcrestore），channelpageshowmostnear巡inspectstatus。
//   firstsecondarystart 90s afterrunoneround（notetcfull 6h justknow webhook alreadyinvalid）。

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/Autumn-27/artex/notify"
)

const notifyHealthInterval = 6 * time.Hour

// startNotifyHealthLoop start巡inspect循环（幂etc：server New herecallonesecondary）。
func (s *Server) startNotifyHealthLoop() {
	go func() {
		time.Sleep(90 * time.Second) // etc PG/channelconfigurationthen绪
		s.notifyHealthPass(s.ctx)
		t := time.NewTicker(notifyHealthInterval)
		defer t.Stop()
		for {
			select {
			case <-s.ctx.Done():
				return
			case <-t.C:
				s.notifyHealthPass(s.ctx)
			}
		}
	}()
}

// notifyHealthPass 巡inspectoneround：allenablechanneleachprobeonesecondary。
// probefailedonlyrecord，notaffectotherchannel；channelpage/API randomwhencancheckmostnearresult。
func (s *Server) notifyHealthPass(ctx context.Context) {
	pg := s.m.PG()
	if pg == nil {
		return
	}
	rows, err := pg.Query(`SELECT id, kind, config FROM notification_channels WHERE enabled`)
	if err != nil {
		return
	}
	type target struct {
		id     int64
		kind   string
		config []byte
	}
	targets := []target{}
	for rows.Next() {
		var t target
		if err := rows.Scan(&t.id, &t.kind, &t.config); err == nil {
			targets = append(targets, t)
		}
	}
	rows.Close()
	if len(targets) == 0 {
		return
	}
	baseURL := s.notifierBaseURL(pg)
	for _, t := range targets {
		// 巡inspectmessageandmanualtestonecause：canone眼recognizeoutputisprobeandnonrealvulnerability。
		if err := s.probeChannel(ctx, t.kind, t.config, baseURL); err != nil {
			log.Printf("[notify] channel #%d(%s) 巡inspectfailed: %v", t.id, t.kind, err)
			_, _ = pg.Exec(`UPDATE notification_channels SET health_ok=false, health_at=now(), health_err=$1 WHERE id=$2`,
				truncateStr(err.Error(), 300), t.id)
			continue
		}
		_, _ = pg.Exec(`UPDATE notification_channels SET health_ok=true, health_at=now(), health_err='' WHERE id=$1`, t.id)
	}
}

// probeChannel forsinglecountchannelsendprobemessage。
func (s *Server) probeChannel(ctx context.Context, kind string, config []byte, baseURL string) error {
	channel, ok := notify.Get(kind)
	if !ok {
		return fmt.Errorf("channeltype %q notregister", kind)
	}
	var cfg map[string]any
	if len(config) > 0 {
		_ = json.Unmarshal(config, &cfg)
	}
	if err := channel.Validate(cfg); err != nil {
		return err
	}
	pctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	_, err := channel.Send(pctx, cfg, notifyTestMessage(baseURL))
	return err
}
