package bootstrap

import (
	"log"

	server "cards_service/contact-service/internal/cardimport/api/import_service_api"
	"cards_service/contact-service/internal/cardimport/client"
	"cards_service/contact-service/internal/cardimport/pgstorage"
	"cards_service/contact-service/internal/cardimport/producer"
	"cards_service/contact-service/internal/cardimport/services/importService"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func InitContactClient() *client.ContactClient {
	conn, err := grpc.NewClient("127.0.0.1:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Panicf("Ошибка создания клиента контактов: %v", err)
	}
	return client.NewContactClient(conn)
}

func InitImportService(
	storage *pgstorage.PGStorage,
	contacts *client.ContactClient,
	publisher *producer.ImportProducer,
) *importService.ImportService {
	return importService.NewImportService(storage, contacts, publisher)
}

func InitImportServiceAPI(service *importService.ImportService) *server.ImportServiceAPI {
	return server.NewImportServiceAPI(service)
}
