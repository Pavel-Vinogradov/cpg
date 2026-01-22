package handler

//
//type fakeUseCase struct {
//	initResp  *cpgapiapi.AuthInitResponse
//	initErr   error
//	tokenResp *cpgapiapi.AuthTokenResponse
//	tokenErr  error
//	userResp  *cpgapiapi.UserInfoResponse
//	userErr   error
//}
//
//func (f *fakeUseCase) AuthInit(ctx context.Context, req *cpgapiapi.AuthInitRequest) (*cpgapiapi.AuthInitResponse, error) {
//	return f.initResp, f.initErr
//}
//func (f *fakeUseCase) AuthToken(ctx context.Context, req *cpgapiapi.AuthTokenRequest) (*cpgapiapi.AuthTokenResponse, error) {
//	return f.tokenResp, f.tokenErr
//}
//func (f *fakeUseCase) UserInfo(ctx context.Context, req *cpgapiapi.UserInfoRequest) (*cpgapiapi.UserInfoResponse, error) {
//	return f.userResp, f.userErr
//}
//
//var _ authcontracts.UseCase = (*fakeUseCase)(nil)
//
//func TestAuthHandler_AuthInit_ForwardResponse(t *testing.T) {
//	f := &fakeUseCase{initResp: &cpgapiapi.AuthInitResponse{}}
//	h := NewAuthHandler(f)
//
//	resp, err := h.AuthInit(context.Background(), &cpgapiapi.AuthInitRequest{})
//	if err != nil {
//		t.Fatalf("unexpected error: %v", err)
//	}
//	if resp == nil {
//		t.Fatalf("expected non-nil resp")
//	}
//}
//
//func TestAuthHandler_AuthInit_PropagatesError(t *testing.T) {
//	f := &fakeUseCase{initErr: errors.New("boom")}
//	h := NewAuthHandler(f)
//
//	_, err := h.AuthInit(context.Background(), &cpgapiapi.AuthInitRequest{})
//	if err == nil {
//		t.Fatalf("expected error")
//	}
//}
//
//func TestAuthHandler_AuthToken_ForwardResponse(t *testing.T) {
//	f := &fakeUseCase{tokenResp: &cpgapiapi.AuthTokenResponse{}}
//	h := NewAuthHandler(f)
//
//	resp, err := h.AuthToken(context.Background(), &cpgapiapi.AuthTokenRequest{})
//	if err != nil {
//		t.Fatalf("unexpected error: %v", err)
//	}
//	if resp == nil {
//		t.Fatalf("expected non-nil resp")
//	}
//}
//
//func TestAuthHandler_UserInfo_ForwardResponse(t *testing.T) {
//	f := &fakeUseCase{userResp: &cpgapiapi.UserInfoResponse{}}
//	h := NewAuthHandler(f)
//
//	resp, err := h.UserInfo(context.Background(), &cpgapiapi.UserInfoRequest{})
//	if err != nil {
//		t.Fatalf("unexpected error: %v", err)
//	}
//	if resp == nil {
//		t.Fatalf("expected non-nil resp")
//	}
//}
