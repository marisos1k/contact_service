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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func AppRun(
	api pb.ContactServiceServer,
	contactConsumer *consumer.ContactInfoUpsertConsumer,
) {

	if contactConsumer != nil {
		go contactConsumer.Consume(context.Background())
	}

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

	conn, err := grpc.NewClient("127.0.0.1:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := registerRoutes(ctx, mux, conn); err != nil {
		return err
	}
	slog.Info("REST Gateway запущен на порту 8080")
	slog.Info("Swagger UI: http://127.0.0.1:8080/docs/")
	return http.ListenAndServe("127.0.0.1:8080", withBook(withSwagger(mux)))
}

func registerRoutes(ctx context.Context, mux *runtime.ServeMux, conn *grpc.ClientConn) error {
	if err := pb.RegisterContactServiceHandler(ctx, mux, conn); err != nil {
		return err
	}

	client := pb.NewContactServiceClient(conn)
	return mux.HandlePath(http.MethodPost, "/contacts/check-duplicate", func(w http.ResponseWriter, r *http.Request, _ map[string]string) {
		in, out := runtime.MarshalerForRequest(mux, r)
		var req pb.CheckDuplicateRequest
		if err := in.NewDecoder(r.Body).Decode(&req); err != nil {
			runtime.HTTPError(r.Context(), mux, out, w, r, status.Error(codes.InvalidArgument, "Проверьте JSON запроса"))
			return
		}
		result, err := client.CheckDuplicate(r.Context(), &req)
		if err != nil {
			runtime.HTTPError(r.Context(), mux, out, w, r, err)
			return
		}
		runtime.ForwardResponseMessage(r.Context(), mux, out, w, r, result)
	})
}
