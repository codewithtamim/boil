package main

import (
	"log"

	"github.com/codewithtamim/go-clean-arch/internal/config"
	httpDelivery "github.com/codewithtamim/go-clean-arch/internal/delivery/http"
	"github.com/codewithtamim/go-clean-arch/internal/delivery/http/handler"
	mysqlRepo "github.com/codewithtamim/go-clean-arch/internal/repository/mysql"
	"github.com/codewithtamim/go-clean-arch/internal/usecase"
)

func main() {
	cfg := config.Load()

	db, err := mysqlRepo.Connect(mysqlRepo.DSNConfig{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		DBName:   cfg.DBName,
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	db.AutoMigrate(&mysqlRepo.UserModel{}, &mysqlRepo.OrderModel{})

	userRepo := mysqlRepo.NewUserRepository(db)
	orderRepo := mysqlRepo.NewOrderRepository(db)

	userUseCase := usecase.NewUserUseCase(userRepo)
	orderUseCase := usecase.NewOrderUseCase(orderRepo)

	userHandler := handler.NewUserHandler(userUseCase)
	orderHandler := handler.NewOrderHandler(orderUseCase)

	app := httpDelivery.NewRouter(userHandler, orderHandler)

	addr := ":" + cfg.ServerPort
	log.Printf("Server starting on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
