package main

import (
	moderationv1 "github.com/99xiangqin/dating-shared/gen/dating/moderation/v1"
	verificationv1 "github.com/99xiangqin/dating-shared/gen/dating/verification/v1"
	"github.com/99xiangqin/dating-shared/service"
	"github.com/99xiangqin/dating-verification/internal/moderation"
	"github.com/99xiangqin/dating-verification/internal/verification"
	"google.golang.org/grpc"
)

func main() {
	service.RunRPC("verification", register)
}

func register(server *grpc.Server) {
	verificationv1.RegisterVerificationServiceServer(server, &verification.Server{})
	moderationv1.RegisterModerationServiceServer(server, &moderation.Server{})
}
