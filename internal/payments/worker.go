package payments

import (
	"context"
	"fmt"
	"log"
	"ticketFlow/gen/paymentv1"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PaymentWorker struct {
	repo       *Repository
	service    *Service
	grpcClient paymentv1.PaymentServiceClient
}

func NewPaymentWorker(repo *Repository, service *Service, grpcClient paymentv1.PaymentServiceClient) *PaymentWorker {
	return &PaymentWorker{repo: repo, service: service, grpcClient: grpcClient}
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

		// grpc
		grpcCtx, cancel := context.WithTimeout(workerCtx, 3*time.Second)

		req := &paymentv1.ProcessPaymentRequest{AttemptId: int64(id)}

		response, err := pw.grpcClient.ProcessPayment(grpcCtx, req)
		cancel()

		if err != nil {
			log.Printf("processing: id= %v, code=%v, err=%s\n", id, status.Code(err), err)

			if status.Code(err) == codes.DeadlineExceeded {
				err := pw.repo.IncreaseFailure(workerCtx, id)
				if err != nil {
					return fmt.Errorf("worker increase failure: %w", err)
				}
				continue
			}

			if status.Code(err) == codes.Unavailable {
				err := pw.repo.IncreaseFailure(workerCtx, id)
				if err != nil {
					return fmt.Errorf("worker increase failure: %w", err)
				}
				return nil
			}

			if status.Code(err) == codes.InvalidArgument {
				err := pw.repo.SetAsidePayment(workerCtx, id)
				if err != nil {
					return fmt.Errorf("worker set aside payment: %w", err)
				}
			}

			if status.Code(err) == codes.Canceled {
				return fmt.Errorf("grpc canceled: %w", err)
			}
			continue
		}

		var newPaymentStatus string

		status := response.GetStatus()
		switch status {
		case paymentv1.PaymentStatus_PAYMENT_STATUS_SUCCESS:
			newPaymentStatus = "success"
		case paymentv1.PaymentStatus_PAYMENT_STATUS_DENIED:
			newPaymentStatus = "denied"
		default:
			log.Printf("grpc: unexpected payment status %v", status)
			continue
		}

		//
		err = pw.service.ApplyPaymentResult(workerCtx, id, newPaymentStatus)

		if err != nil {
			log.Printf("apply payment: id= %v, err=%s\n", id, err.Error())
		}
	}

	return nil
}
