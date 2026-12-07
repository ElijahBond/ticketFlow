package payments

import (
	"context"
	"fmt"
	"log"
	"time"
)

type PaymentWorker struct {
	repo    *Repository
	service *Service
}

func NewPaymentWorker(repo *Repository, service *Service) *PaymentWorker {
	return &PaymentWorker{repo: repo, service: service}
}

func (pw PaymentWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	log.Println("payment worker starting")

	err := pw.Processing(ctx)
	if err != nil {
		log.Println(err.Error())
	}

	for {
		select {
		case <-ctx.Done():
			log.Println("payment worker stopped because context canceled")
			return
		case <-ticker.C:
			err := pw.Processing(ctx)
			if err != nil {
				log.Println(err.Error())
			}
		}
	}
}

func (pw PaymentWorker) Processing(ctx context.Context) error {
	payments, err := pw.repo.GetPendingsPayments(ctx)
	if err != nil {
		log.Printf("get pendings payments: %v", err)
		return fmt.Errorf("get pendings payments: %w", err)
	}

	for _, id := range payments {
		if ctx.Err() != nil {
			return fmt.Errorf("context cancel: %w", ctx.Err())
		}

		newPaymentStatus, err := payment_simulator(id)
		if err != nil {
			log.Printf("processing: id= %v, err=%s\n", id, err.Error())
			continue
		}
		err = pw.service.ApplyPaymentResult(ctx, id, newPaymentStatus)

		if err != nil {
			log.Printf("apply payment: id= %v, err=%s\n", id, err.Error())
		}
	}

	return nil
}
