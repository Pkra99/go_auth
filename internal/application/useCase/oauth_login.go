package useCase

// =============================================================================
// OAUTH LOGIN USE CASE
// =============================================================================

// STEP 1: Define OAuthLoginUseCase struct
// - userRepo repository.UserRepository
// - tokenRepo repository.TokenRepository
// - sessionRepo repository.SessionRepository
// - providers *oauth.ProviderRegistry

// STEP 2: Implement NewOAuthLoginUseCase constructor
// - Accept all repos and provider registry
// - Return new instance

// STEP 3: Implement GetAuthURL(providerName, state string) (string, error)
// - Get provider from registry
// - Return error if provider not found
// - Return provider.GetAuthURL(state)

// STEP 4: Define OAuthLoginRequest struct
// - Provider string
// - Code string
// - State string

// STEP 5: Implement Execute(ctx, req) (*dto.LoginResponse, error)
//
// Step 5a: Get provider from registry
// - Return error if not found
//
// Step 5b: Exchange code for user info
// - provider.ExchangeCode(ctx, req.Code)
// - Return error if failed
//
// Step 5c: Find or create user
// - userRepo.GetByEmail(ctx, userInfo.Email)
// - If not found, create new user with OAuth fields
// - userRepo.Create(ctx, user)
//
// Step 5d: Generate JWT tokens
// - jwt.GenerateToken(user.ID) for access token
// - jwt.GenerateToken(user.ID) for refresh token
//
// Step 5e: Save refresh token
// - tokenRepo.Create(ctx, tokenEntity)
//
// Step 5f: Create session
// - sessionRepo.Create(ctx, session)
//
// Step 5g: Return LoginResponse
// - AccessToken, RefreshToken, User info
