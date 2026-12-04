package common

import (
	"context"
	"fmt"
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
	anyProto, _ := anypb.New(&commonv1.TokenResponse{Token: "hello token nurbek"})

	//произвольное JSON-подобное значение: число, строка, bool, null, список, объект
	anyGoValue, _ := structpb.NewValue(map[string]any{"name": "Nurbek"})
	//anyGoValue, _ := structpb.NewValue(1)

	//structVar, _ := structpb.NewStruct(map[string]any{"name": "Nurbek"})
	//anyGoValue := structpb.NewStructValue(structVar)

	//anyGoValue := structpb.NewStringValue("true")
	/*anyGoValue := structpb.NewListValue(&structpb.ListValue{
		Values: []*structpb.Value{
			structpb.NewStringValue("true"),
		},
	})*/
	/*list, _ := structpb.NewList([]any{1, "2"})
	anyGoValue := structpb.NewListValue(list)*/

	var _ *structpb.Value = anyGoValue

	jsonValue, err := structpb.NewStruct(map[string]any{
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
		Id:         int32(1),
		Id2:        int64(2),
		Id3:        float64(3.3), //double
		Id4:        float32(4.4), //float
		AnyProto:   anyProto,
		AnyGoValue: anyGoValue,
		JsonValue:  jsonValue,
		Status:     commonv1.Status_STATUS_ACTIVE,
		Time:       t,
		Person:     &p,
	}, nil
}

func (h *CommonGrpcHandler) GetTheSame(ctx context.Context, m *commonv1.HelloMessage) (*commonv1.HelloMessage, error) {
	fmt.Println("m.Id", m.Id)
	fmt.Println("m.Id2", m.Id2)
	fmt.Println("m.Id3", m.Id3)
	fmt.Println("m.Id4", m.Id4)

	fmt.Println("m.Person.Name", m.Person.Name)

	anyProto, err := m.AnyProto.UnmarshalNew()
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "поле a: %v", err)
	}
	fmt.Println("Token", anyProto.(*commonv1.TokenResponse).Token)

	fmt.Println("Status", m.Status)
	fmt.Println("time", m.Time)

	fmt.Println("AnyGoValue name->", m.AnyGoValue.AsInterface().(map[string]any)["name"])
	fmt.Println("AnyGoValue", m.AnyGoValue.GetKind().(*structpb.Value_StructValue).StructValue)
	fmt.Println("AnyGoValue name", m.AnyGoValue.GetKind().(*structpb.Value_StructValue).StructValue.Fields["name"])

	jsonMap := m.JsonValue.AsMap()
	fmt.Println("map", jsonMap)
	fmt.Println("map map", jsonMap["map"])
	fmt.Println("map debug", jsonMap["debug"])

	return m, nil
}
