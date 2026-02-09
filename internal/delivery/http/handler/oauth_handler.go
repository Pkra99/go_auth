package handler

// =============================================================================
// OAUTH HANDLER
// =============================================================================

// STEP 1: Define OAuthHandler struct
// - oauthLoginUC *useCase.OAuthLoginUseCase

// STEP 2: Implement NewOAuthHandler constructor
// - Accept OAuthLoginUseCase
// - Return new instance

// STEP 3: Implement generateState() string
// - Create 16 random bytes
// - Return base64 encoded string

// STEP 4: Implement GoogleAuth(w, r) - GET /auth/oauth/google
// - Generate state for CSRF protection
// - (Optional) Store state in cookie/session
// - Get auth URL: oauthLoginUC.GetAuthURL("google", state)
// - Redirect to Google: http.Redirect(w, r, authURL, 307)

// STEP 5: Implement GoogleCallback(w, r) - GET /auth/oauth/google/callback
// - Get code from query: r.URL.Query().Get("code")
// - Return error if code is empty
// - Get state from query: r.URL.Query().Get("state")
// - (Optional) Validate state matches stored state
// - Check for error: r.URL.Query().Get("error")
// - Create OAuthLoginRequest{Provider: "google", Code: code, State: state}
// - Call oauthLoginUC.Execute(ctx, req)
// - Return JSON response with tokens
