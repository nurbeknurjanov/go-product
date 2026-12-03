package common

import (
	"context"
	grpcCommon "github.com/nurbeknurjanov/go-product-proto/gen/common"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"time"
)

func (h *CommonGrpcHandler) GetHello(ctx context.Context, _ *emptypb.Empty) (*grpcCommon.HelloMessage, error) {
	a, err := anypb.New(&grpcCommon.TokenResponse{Token: "hello token"})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	meta, err := structpb.NewStruct(map[string]any{
		"source": "go-product",
		"debug":  true,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &grpcCommon.HelloMessage{
		Id:     1,
		Id2:    2,
		Id3:    3.3,
		Id4:    4.4,
		A:      a,
		B:      structpb.NewStringValue("hello"),
		Meta:   meta,
		Status: grpcCommon.Status_STATUS_ACTIVE,
		Time:   timestamppb.New(time.Now()),
	}, nil
}
