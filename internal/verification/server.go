package verification

import (
	"context"

	pb "github.com/99xiangqin/dating-shared/gen/dating/verification/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Server 是认证域边界。业务处理器有意暂不实现。
type Server struct {
	pb.UnimplementedVerificationServiceServer
}

func (*Server) StartVerification(context.Context, *pb.StartVerificationRequest) (*pb.Verification, error) {
	return nil, status.Error(codes.Unimplemented, "verification.StartVerification is not implemented")
}

func (*Server) GetVerification(context.Context, *pb.GetVerificationRequest) (*pb.Verification, error) {
	return nil, status.Error(codes.Unimplemented, "verification.GetVerification is not implemented")
}
