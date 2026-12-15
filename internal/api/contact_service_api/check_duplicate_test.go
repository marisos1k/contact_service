package contact_service_api

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	pb "cards_service/contact-service/internal/pb/contacts"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type duplicateTestService struct{ contactService }

func (s duplicateTestService) CheckDuplicate(ctx context.Context, phone string) (int64, bool, error) {
	switch phone {
	case "79991234567":
		return 7, true, nil
	case "error":
		return 0, false, errors.New("storage unavailable")
	}
	return 0, false, nil
}

func TestCheckDuplicate(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	pb.RegisterContactServiceServer(server, NewContactServiceAPI(duplicateTestService{}))
	go server.Serve(listener)
	defer server.Stop()

	conn, err := grpc.NewClient("passthrough:///contacts", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client := pb.NewContactServiceClient(conn)

	for _, tc := range []struct {
		phone  string
		exists bool
		id     int64
		code   codes.Code
	}{
		{"79991234567", true, 7, codes.OK},
		{"79990000000", false, 0, codes.OK},
		{"  ", false, 0, codes.InvalidArgument},
		{"error", false, 0, codes.Internal},
	} {
		res, err := client.CheckDuplicate(ctx, &pb.CheckDuplicateRequest{Phone: tc.phone})
		if status.Code(err) != tc.code || res.GetExists() != tc.exists || res.GetContactId() != tc.id {
			t.Errorf("%q: response=%v error=%v", tc.phone, res, err)
		}
	}
}
