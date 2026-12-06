package file

import (
	"context"
	"github.com/nurbeknurjanov/go-product-proto/gen/file"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"os"
	"path/filepath"
)

func (s *FileGrpcHandler) UploadFile(ctx context.Context, req *file.UploadFileRequest) (*file.UploadFileResponse, error) {
	if len(req.Data) == 0 {
		return nil, status.Error(codes.InvalidArgument, "empty file")
	}
	name := filepath.Base(req.Name)
	if err := os.WriteFile(filepath.Join("public/uploads", name), req.Data, 0644); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &file.UploadFileResponse{Id: name, Size: int64(len(req.Data))}, nil
}

func (s *FileGrpcHandler) GetFile(ctx context.Context, req *file.GetFileRequest) (*file.GetFileResponse, error) {
	name := filepath.Base(req.Name)
	data, err := os.ReadFile(filepath.Join("public/uploads", name))
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}
	return &file.GetFileResponse{Name: name, Data: data}, nil
}
