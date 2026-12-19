package bootstrap

import (
	"context"
	"log"
	"log/slog"
	"net"
	"net/http"

	docs "cards_service/contact-service/internal/bootstrap"
	"cards_service/contact-service/internal/cardimport/consumer"
	"cards_service/contact-service/internal/cardimport/pb"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const grpcAddress = "127.0.0.1:50052"

func AppRun(api pb.CardImportServiceServer, importConsumer *consumer.ImportConsumer) {
	go importConsumer.Consume(context.Background())
	go func() {
		if err := runGRPCServer(api); err != nil {
			log.Panicf("Ошибка gRPC: %v", err)
		}
	}()
	if err := runGatewayServer(); err != nil {
		log.Panicf("Ошибка Gateway: %v", err)
	}
}

func runGRPCServer(api pb.CardImportServiceServer) error {
	listener, err := net.Listen("tcp", grpcAddress)
	if err != nil {
		return err
	}

	server := grpc.NewServer(grpc.MaxRecvMsgSize(14 << 20))
	pb.RegisterCardImportServiceServer(server, api)
	slog.Info("gRPC-сервер импорта запущен на порту 50052")
	return server.Serve(listener)
}

func runGatewayServer() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := pb.RegisterCardImportServiceHandlerFromEndpoint(ctx, mux, grpcAddress, opts); err != nil {
		return err
	}

	slog.Info("Swagger UI: http://127.0.0.1:8082/docs/")
	return http.ListenAndServe("127.0.0.1:8082", http.MaxBytesHandler(docs.ImportSwagger(mux), 14<<20))
}
