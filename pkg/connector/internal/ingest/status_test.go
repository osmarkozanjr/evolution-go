package ingest

import (
	"context"
	"log/slog"
	"testing"

	"github.com/evolution-foundation/evolution-go/pkg/connector/internal/chatwoot"
	"github.com/evolution-foundation/evolution-go/pkg/connector/internal/model"
)

// fakeBotCW simula o Chatwoot só no que createBotMessage usa; o resto do
// Client vem da interface embutida (nil) e quebraria se fosse chamado.
type fakeBotCW struct {
	chatwoot.Client
	contact      *chatwoot.Contact
	openConv     *chatwoot.Conversation
	created      int
	messagesInto []int
}

func (f *fakeBotCW) SearchContact(context.Context, *model.ChatwootConfig, string) (*chatwoot.Contact, error) {
	return f.contact, nil
}
func (f *fakeBotCW) GetOpenConversation(context.Context, *model.ChatwootConfig, int, int) (*chatwoot.Conversation, error) {
	return f.openConv, nil
}
func (f *fakeBotCW) CreateConversation(_ context.Context, _ *model.ChatwootConfig, _, _ int, status string) (*chatwoot.Conversation, error) {
	if status != "open" {
		panic("conversa do bot deve nascer aberta, veio " + status)
	}
	f.created++
	f.openConv = &chatwoot.Conversation{ID: 99}
	return f.openConv, nil
}
func (f *fakeBotCW) CreateMessage(_ context.Context, _ *model.ChatwootConfig, convID int, _, _ string, _ []chatwoot.Attachment, _ string) (*chatwoot.Message, error) {
	f.messagesInto = append(f.messagesInto, convID)
	return &chatwoot.Message{}, nil
}

func TestBotMessageRecriaConversaResolvida(t *testing.T) {
	cw := &fakeBotCW{contact: &chatwoot.Contact{ID: 7, PhoneNumber: botContactPhone}}
	s := New(newFakeStore(), cw, nil, nil, slog.Default())
	cfg := &model.ChatwootConfig{InstanceID: "i1", InboxID: 3}

	for i := 0; i < 2; i++ {
		if err := s.createBotMessage(context.Background(), cfg, "QR", nil); err != nil {
			t.Fatal(err)
		}
	}
	if cw.created != 1 {
		t.Fatalf("esperava criar a conversa uma vez, criou %d", cw.created)
	}
	if len(cw.messagesInto) != 2 || cw.messagesInto[0] != 99 || cw.messagesInto[1] != 99 {
		t.Fatalf("mensagens deveriam ir para a conversa 99, foram para %v", cw.messagesInto)
	}
}

func TestBotMessageIgnoraClienteComNumeroParecido(t *testing.T) {
	cw := &fakeBotCW{contact: &chatwoot.Contact{ID: 8, PhoneNumber: "+5543912345678"}}
	s := New(newFakeStore(), cw, nil, nil, slog.Default())
	cfg := &model.ChatwootConfig{InstanceID: "i1", InboxID: 3}

	if err := s.createBotMessage(context.Background(), cfg, "QR", nil); err != nil {
		t.Fatal(err)
	}
	if cw.created != 0 || len(cw.messagesInto) != 0 {
		t.Fatalf("não podia criar conversa/mensagem com cliente: created=%d msgs=%v", cw.created, cw.messagesInto)
	}
}
