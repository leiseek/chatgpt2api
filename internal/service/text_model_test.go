package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/basketikun/chatgpt2api/internal/config"
	"github.com/basketikun/chatgpt2api/internal/repository"
)

func TestTextModelSelection(t *testing.T) {
	repo, err := repository.Open("sqlite:///" + filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	cfg := &config.Config{DefaultModel: "configured-model"}
	proxy := NewProxyService(cfg)
	accounts := NewAccountService(repo, proxy)
	logs := NewLogService(repo)
	ai := NewAIService(accounts, NewCatalogService(accounts, proxy, cfg), nil, logs, proxy, cfg)

	for _, test := range []struct {
		name   string
		model  string
		search bool
		want   string
	}{
		{name: "omitted", want: "gpt-6-instant"},
		{name: "auto", model: "auto", want: "gpt-6-instant"},
		{name: "explicit", model: "gpt-6-thinking", want: "gpt-6-thinking"},
		{name: "search", model: "auto", search: true, want: "configured-model"},
	} {
		t.Run(test.name, func(t *testing.T) {
			call := logs.NewCallLog(Identity{Plans: []string{"plus"}}, "/v1/chat/completions", test.model, "对话 ", "", time.Now())
			_, err := ai.Text(context.Background(), test.model, nil, "", test.search, nil, call)
			if err == nil {
				t.Fatal("expected error without accounts")
			}
			if got := call.detail["model"]; got != test.want {
				t.Fatalf("selected model = %q, want %q", got, test.want)
			}
		})
	}
}
