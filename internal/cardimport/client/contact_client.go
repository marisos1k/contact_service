package client

import (
	"context"

	pb "cards_service/contact-service/internal/pb/contacts"
	"google.golang.org/grpc"
)

type ContactClient struct {
	conn   *grpc.ClientConn
	client pb.ContactServiceClient
}

func NewContactClient(conn *grpc.ClientConn) *ContactClient {
	return &ContactClient{conn: conn, client: pb.NewContactServiceClient(conn)}
}

func (c *ContactClient) CheckDuplicate(ctx context.Context, phone string) (int64, bool, error) {
	response, err := c.client.CheckDuplicate(ctx, &pb.CheckDuplicateRequest{Phone: phone})
	if err != nil {
		return 0, false, err
	}
	return response.ContactId, response.Exists, nil
}

func (c *ContactClient) Close() error {
	return c.conn.Close()
}
