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
	workerCtx, cancelWorkerCtx := context.WithCancel(context.Background())
	defer cancelWorkerCtx()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	log.Println("payment worker starting")

	go func() {
		<-ctx.Done()
		<-time.After(5 * time.Second)
		cancelWorkerCtx()
	}()

	err := pw.Processing(ctx, workerCtx)
	if err != nil {
		log.Println(err.Error())
	}

	for {
		select {
		case <-ctx.Done():
			log.Println("payment worker stopped because context canceled")
			return
		case <-ticker.C:
			err := pw.Processing(ctx, workerCtx)
			if err != nil {
				log.Println(err.Error())
			}
		}
	}
}

func (pw PaymentWorker) Processing(appCtx context.Context, workerCtx context.Context) error {
	if appCtx.Err() != nil {
		return nil
	}

	payments, err := pw.repo.GetPendingsPayments(workerCtx)
	if err != nil {
		log.Printf("get pendings payments: %v", err)
		return fmt.Errorf("get pendings payments: %w", err)
	}

	for _, id := range payments {
		if appCtx.Err() != nil {
			return nil
		}

		if workerCtx.Err() != nil {
			return nil
		}

		newPaymentStatus, err := payment_simulator(id)
		if err != nil {
			log.Printf("processing: id= %v, err=%s\n", id, err.Error())
			continue
		}
		err = pw.service.ApplyPaymentResult(workerCtx, id, newPaymentStatus)

		if err != nil {
			log.Printf("apply payment: id= %v, err=%s\n", id, err.Error())
		}
	}

	return nil
}
