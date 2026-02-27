module github.com/jamesryancoleman/particle

go 1.25.0

// use below for Docker
// replace github.com/jamesryancoleman/bos => ../../
// use below for local

replace github.com/jamesryancoleman/bos => ../../

require (
	github.com/jamesryancoleman/bos v0.0.0-00010101000000-000000000000
	google.golang.org/grpc v1.79.1
	google.golang.org/protobuf v1.36.11
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
	github.com/redis/go-redis/v9 v9.7.1 // indirect
	golang.org/x/net v0.49.0 // indirect
	golang.org/x/sys v0.40.0 // indirect
	golang.org/x/text v0.33.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260209200024-4cfbd4190f57 // indirect
)
