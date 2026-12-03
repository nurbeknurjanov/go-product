package common

import (
	"context"
	"github.com/nurbeknurjanov/go-product-proto/gen/common"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"time"
)

type Person struct {
	Name string
}

func (h *CommonGrpcHandler) GetHello(ctx context.Context, _ *emptypb.Empty) (*commonv1.HelloMessage, error) {
	a, _ := anypb.New(&commonv1.TokenResponse{Token: "hello token"})

	//произвольное JSON-подобное значение: число, строка, bool, null, список, объект
	b := structpb.NewStringValue("true")
	//b := structpb.NewStringValue("hello")

	m, err := structpb.NewStruct(map[string]any{
		"map":   "object",
		"debug": true,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	t := timestamppb.New(time.Now())

	p := commonv1.Person{
		Name: "Nurbek",
	}
	p.Name = "Aida"
	return &commonv1.HelloMessage{
		Id:     int32(1),
		Id2:    int64(2),
		Id3:    float64(3.3), //double
		Id4:    float32(4.4), //float
		A:      a,
		B:      b,
		M:      m,
		Status: commonv1.Status_STATUS_ACTIVE,
		Time:   t,
		Person: &p,
	}, nil
}
