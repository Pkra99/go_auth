package grpc

// GRPCServer handles gRPC requests for the authentication service

// Dependencies:
// - AuthService (proto generated service interface)
// - Use cases (RegisterUseCase, LoginUseCase, etc.)
// - Config (server port, TLS settings)
// - Logger

// Steps to create gRPC server:

// 1. Define Server struct
//    - grpcServer: *grpc.Server
//    - listener: net.Listener
//    - config: server configuration (port, host)
//    - authService: AuthServiceServer implementation

// 2. Create NewServer constructor
//    - Accept use cases and config as parameters
//    - Create net.Listen("tcp", address)
//    - Create grpc.NewServer() with options:
//      - grpc.UnaryInterceptor() for logging/auth middleware
//      - grpc.MaxRecvMsgSize() for message size limits
//    - Register AuthServiceServer with grpc.RegisterService()
//    - Register reflection for debugging (optional)
//    - Return Server instance

// 3. Implement Start() method
//    - Log server starting message with address
//    - Call grpcServer.Serve(listener)
//    - Return error if startup fails

// 4. Implement Shutdown() method for graceful shutdown
//    - Call grpcServer.GracefulStop()
//    - Log shutdown complete message

// 5. Implement AuthServiceServer interface methods
//    - Register(ctx, req) -> RegisterResponse, error
//    - Login(ctx, req) -> LoginResponse, error
//    - RefreshToken(ctx, req) -> RefreshTokenResponse, error
//    - VerifyToken(ctx, req) -> VerifyTokenResponse, error
//    - Logout(ctx, req) -> LogoutResponse, error

// 6. Wire up in main.go
//    - Load configuration
//    - Initialize database connection
//    - Initialize repositories
//    - Initialize use cases
//    - Create gRPC server with use cases
//    - Start server in goroutine
//    - Listen for OS signals (SIGINT, SIGTERM)
//    - Call Shutdown() on signal received
