package main

import (
	"context"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"order-services/config"
	"order-services/internal/cache"
	"order-services/internal/domain"
	"order-services/internal/repository"
	"order-services/internal/service"
	httptransport "order-services/internal/transport/http"
	"order-services/internal/transport/messaging"
	"order-services/internal/worker"
)

func main() {
	cfg := config.Load()

	// DB
	db, err := gorm.Open(mysql.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	// automigrate order table
	if err := db.AutoMigrate(&domain.Order{}); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	// redis
	rdb := cache.NewRedis(cfg.RedisAddr, cfg.RedisPass)
	defer rdb.Close()

	// rabbitmq
	mq, err := messaging.NewRabbitMQ(cfg.RabbitURL)
	if err != nil {
		log.Fatalf("rabbit: %v", err)
	}
	defer mq.Close()

	// repo & svc
	repo := repository.NewOrderRepo(db)
	svc := service.NewOrderService(repo, rdb, mq, cfg.ProductSvcURL)
	handler := httptransport.NewHandler(svc)

	// worker
	w := worker.NewWorker(repo, svc, mq)
	if err := w.Start(context.Background()); err != nil {
		log.Fatalf("worker start: %v", err)
	}

	// Gin server
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	handler.Register(r)

	srvAddr := ":" + cfg.Port
	log.Println("starting server on", srvAddr)
	if err := r.Run(srvAddr); err != nil {
		log.Fatalf("server: %v", err)
	}

	// allow worker to stop gracefully (omitted for brevity)
	time.Sleep(1 * time.Second)
}
