package particle

import (
	"context"
	"fmt"
	"log"
	"net"

	"github.com/jamesryancoleman/bos/common"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	common.UnimplementedDeviceControlServer
	Addr  string
	Token string
}

func GetAccessToken() (string, error) {
	// read the particle token
	var c = common.NewRedisClient()
	tokenKey := common.RedisKey{
		Ns:    common.DriversNamespace,
		Scope: ParticleScope,
		Key:   TokenKey,
	}
	token, err := c.Get(tokenKey)
	if err != nil {
		common.TermLog.Error("failed to get token", "key", tokenKey, "error", err)
		common.FileLog.Error("failed to get token", "key", tokenKey, "error", err)
		return "", fmt.Errorf("unable to get token @ %s", tokenKey)
	}
	if token == "" {
		common.TermLog.Error("token is blank, update in redis", "key", tokenKey)
		common.FileLog.Error("token is blank, update in redis", "key", tokenKey)
		return "", fmt.Errorf("unable to get token @ %s", tokenKey)
	}
	return token, nil
}

func NewServer(listenAddr string) *Server {
	token, err := GetAccessToken()
	if err != nil {
		panic("failed to get access token from redis")
	}
	s := &Server{
		Addr:  listenAddr,
		Token: token,
	}
	s.Start(listenAddr)
	return s
}

func (s *Server) Start(listenAddr string) {
	s.Addr = listenAddr
	lis, err := net.Listen("tcp", s.Addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	common.RegisterDeviceControlServer(grpcServer, s)

	common.TermLog.Info("server started", "listenAddr", s.Addr)
	common.FileLog.Info("server started", "listen_addr", s.Addr)

	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()
}

func (s *Server) Get(ctx context.Context, req *common.GetRequest) (*common.GetResponse, error) {
	keys := req.GetKeys()
	pairs := make([]*common.GetPair, len(keys))

	for i, k := range keys {
		deviceID, label, err := ParseUri(k)
		if err != nil {
			errMsg := err.Error()
			common.TermLog.Warn("parse error", "key", k, "error", errMsg)
			pairs[i] = &common.GetPair{
				Error:    common.GetError_GET_ERROR_UNSPECIFIED.Enum(),
				ErrorMsg: &errMsg,
			}
			continue
		}

		v, err := GetVariable(deviceID, label, s.Token)
		if err != nil {
			errMsg := err.Error()
			common.TermLog.Warn("GetVariable failed", "device", deviceID, "label", label, "error", errMsg)
			pairs[i] = &common.GetPair{
				Error:    common.GetError_GET_ERROR_UNSPECIFIED.Enum(),
				ErrorMsg: &errMsg,
				Dtype:    common.Dtype_FLOAT.Enum(),
			}
			continue
		}

		pairs[i] = &common.GetPair{
			Key:   k,
			Value: fmt.Sprintf("%v", v),
			Time:  timestamppb.Now(),
		}
	}

	return &common.GetResponse{Pairs: pairs}, nil
}

func (s *Server) Set(ctx context.Context, req *common.SetRequest) (*common.SetResponse, error) {
	pairs := req.GetPairs()
	token, err := GetAccessToken()
	if err != nil {
		e := fmt.Errorf("access token not set in Redis")
		errStr := e.Error()
		return &common.SetResponse{
			ErrorMsg: &errStr,
		}, fmt.Errorf("access token not set in Redis")
	}

	for i, p := range pairs {
		resp, err := CallFunction(p.GetKey(), p.GetValue(), token)
		if err != nil {
			errStr := err.Error()
			pairs[i].ErrorMsg = &errStr
		} else if resp != 1 {
			errStr := fmt.Errorf("call returned error code %d from particle.io", resp).Error()
			pairs[i].ErrorMsg = &errStr
		} else {
			pairs[i].Ok = true
		}
	}

	return &common.SetResponse{
		Pairs: pairs,
	}, nil
}
