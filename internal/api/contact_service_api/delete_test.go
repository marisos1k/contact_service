package contact_service_api

import (
	"context"
	"net/http/httptest"
	"testing"

	pb "cards_service/contact-service/internal/pb/contacts"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
)

type deleteTestService struct {
	contactService
	ids map[int64]bool
}

func (s *deleteTestService) DeleteContact(ctx context.Context, id int64) (bool, error) {
	found := s.ids[id]
	delete(s.ids, id)
	return found, nil
}

func TestDeleteContact(t *testing.T) {
	service := &deleteTestService{ids: map[int64]bool{1: true, 3: true}}
	mux := runtime.NewServeMux()
	if err := pb.RegisterContactServiceHandlerServer(context.Background(), mux, NewContactServiceAPI(service)); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		id   string
		code int
	}{{"1", 200}, {"1", 404}, {"0", 400}, {"-1", 400}} {
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, httptest.NewRequest("DELETE", "/contacts/"+test.id, nil))
		t.Log(test.id, res.Code)
		if res.Code != test.code {
			t.Fatalf("ID %s: %s", test.id, res.Body.String())
		}
	}
	if !service.ids[3] {
		t.Fatal("удалён другой контакт")
	}
}
