package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/joinName177/hh3-006-observatory-cancel/internal/domain"
	"github.com/joinName177/hh3-006-observatory-cancel/internal/service"
	"github.com/joinName177/hh3-006-observatory-cancel/internal/storage"
	"time"
)

func main() {
	data := flag.String("data", "./data/observatory.json", "state file")
	flag.Parse()
	o := service.New(storage.NewJSON(*data))
	ctx := context.Background()
	_, _ = o.CreateSubscription(ctx, "demo", "operator", []string{"north-01"}, 24*time.Hour)
	_, _ = o.Raise(ctx, "demo-alert", "north-01", "sensor threshold exceeded", domain.Warning)
	snap, err := o.Refresh(ctx, "demo")
	if err != nil {
		panic(err)
	}
	fmt.Printf("subscription=%s open_alerts=%d\n", snap.SubscriptionID, snap.OpenCount())
}
