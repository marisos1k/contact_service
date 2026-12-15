package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"

	"cards_service/contact-service/internal/consumer"
	pb "cards_service/contact-service/internal/pb/contacts"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func AppRun(
	api pb.ContactServiceServer,
	contactConsumer *consumer.ContactInfoUpsertConsumer,
) {

	go contactConsumer.Consume(context.Background())

	go func() {
		if err := runGRPCServer(api); err != nil {
			panic(fmt.Errorf(
				"ошибка запуска gRPC-сервера: %w", err,
			))
		}
	}()

	if err := runGatewayServer(); err != nil {
		panic(fmt.Errorf(
			"ошибка запуска Gateway: %w", err,
		))
	}
}

func runGRPCServer(api pb.ContactServiceServer) error {

	lis, err := net.Listen("tcp", "127.0.0.1:50051")
	if err != nil {
		return err
	}

	s := grpc.NewServer()

	pb.RegisterContactServiceServer(s, api)

	slog.Info("gRPC-сервер запущен на порту 50051")

	return s.Serve(lis)
}

func runGatewayServer() error {

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mux := runtime.NewServeMux()

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	}

	err := pb.RegisterContactServiceHandlerFromEndpoint(
		ctx,
		mux,
		"127.0.0.1:50051",
		opts,
	)

	if err != nil {
		return err
	}

	slog.Info("REST Gateway запущен на порту 8080")

	return http.ListenAndServe("127.0.0.1:8080", mux)
}
