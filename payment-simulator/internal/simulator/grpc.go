package simulator

import (
	"context"
	"log"
	"ticketFlow/gen/paymentv1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GrpcHandler struct {
	service *Service
	paymentv1.UnimplementedPaymentServiceServer
}

func NewGrpcHandler(service *Service) *GrpcHandler {
	return &GrpcHandler{service: service}
}

func (g *GrpcHandler) ProcessPayment(
	ctx context.Context,
	req *paymentv1.ProcessPaymentRequest,
) (*paymentv1.ProcessPaymentResponse, error) {
	if req == nil || req.GetAttemptId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "attempt_id must be positive")
	}

	paymentStatus, err := g.service.ProcessPayment(ctx, req.GetAttemptId())
	if err != nil {
		log.Printf("process payment: %v", err)
		return nil, status.Error(codes.Internal, "internal server error")
	}

	var protoStatus paymentv1.PaymentStatus
	switch paymentStatus {
	case "success":
		protoStatus = paymentv1.PaymentStatus_PAYMENT_STATUS_SUCCESS
	case "denied":
		protoStatus = paymentv1.PaymentStatus_PAYMENT_STATUS_DENIED
	default:
		log.Printf("unknown payment status: %q", paymentStatus)
		return nil, status.Error(codes.Internal, "unknown payment status")
	}

	return &paymentv1.ProcessPaymentResponse{Status: protoStatus}, nil
}
