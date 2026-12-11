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
	repo         *Repository
	service      *Service
	grpcClient   paymentv1.PaymentServiceClient
	paymentReady <-chan struct{}
}

func NewPaymentWorker(repo *Repository, service *Service, grpcClient paymentv1.PaymentServiceClient, paymentReady <-chan struct{}) *PaymentWorker {
	return &PaymentWorker{repo: repo, service: service, grpcClient: grpcClient, paymentReady: paymentReady}
}

func (pw PaymentWorker) Start(ctx context.Context) {
	workerCtx, cancelWorkerCtx := context.WithCancel(context.Background())
	defer cancelWorkerCtx()

	log.Println("payment worker starting")

	go func() {
		<-ctx.Done()
		<-time.After(5 * time.Second)
		cancelWorkerCtx()
	}()

	var wait time.Duration // Inspect persisted work immediately on startup.
	for {
		if wait > 0 {
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				log.Println("payment worker stopped because context canceled")
				return
			case <-pw.paymentReady:
				timer.Stop()
			case <-timer.C:
			}
		}
		if ctx.Err() != nil {
			log.Println("payment worker stopped because context canceled")
			return
		}

		processed, nextTry, err := pw.Processing(ctx, workerCtx)
		switch {
		case err != nil:
			log.Println(err)
			wait = 5 * time.Second // Retry a failed database read without a hot loop.
		case processed > 0:
			wait = 2 * time.Second // Re-read after updates and drain the next batch.
		case nextTry.IsZero():
			wait = 15 * time.Minute
		default:
			wait = time.Until(nextTry)
			if wait < time.Second {
				wait = time.Second
			}
			if wait > 15*time.Minute {
				wait = 15 * time.Minute
			}
		}
	}
}

func (pw PaymentWorker) Processing(appCtx context.Context, workerCtx context.Context) (int, time.Time, error) {
	if appCtx.Err() != nil {
		return 0, time.Time{}, nil
	}

	payments, nextTry, err := pw.repo.GetPendingSchedule(workerCtx)
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("get pending schedule: %w", err)
	}

	for _, id := range payments {
		if appCtx.Err() != nil {
			return len(payments), nextTry, nil
		}

		if workerCtx.Err() != nil {
			return len(payments), nextTry, nil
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
					return len(payments), nextTry, fmt.Errorf("worker increase failure: %w", err)
				}
				continue
			}

			if status.Code(err) == codes.Unavailable {
				err := pw.repo.IncreaseFailure(workerCtx, id)
				if err != nil {
					return len(payments), nextTry, fmt.Errorf("worker increase failure: %w", err)
				}
				return len(payments), nextTry, nil
			}

			if status.Code(err) == codes.InvalidArgument {
				err := pw.repo.SetAsidePayment(workerCtx, id)
				if err != nil {
					return len(payments), nextTry, fmt.Errorf("worker set aside payment: %w", err)
				}
			}

			if status.Code(err) == codes.Canceled {
				return len(payments), nextTry, fmt.Errorf("grpc canceled: %w", err)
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

	return len(payments), nextTry, nil
}
