package http_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authhttp "github.com/AchmadZackyGZ/fluids/server/internal/modules/auth/internal/delivery/http"
	"github.com/AchmadZackyGZ/fluids/server/internal/modules/auth/internal/service"
	userContract "github.com/AchmadZackyGZ/fluids/server/internal/modules/user/contracts"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeAuthService struct {
	service.AuthService
	registerRes *service.AuthResponse
	registerErr error
}

func (f *fakeAuthService) Register(_ context.Context, _ service.RegisterReq) (*service.AuthResponse, error) {
	return f.registerRes, f.registerErr
}

// Regresi kontrak: POST /api/v1/auth/register harus pakai envelope
// {"status":"success","data":{...}} agar frontend bisa baca data.data?.token.
func TestRegister_EnvelopeSesuaiKontrak201(t *testing.T) {
	fake := &fakeAuthService{
		registerRes: &service.AuthResponse{
			Token:        "jwt-access-token",
			RefreshToken: "raw-refresh-token",
			User: &userContract.UserDTO{
				ID:       "user-1",
				Username: "zacky",
				Email:    "zacky@fluids.dev",
			},
		},
	}
	h := authhttp.NewAuthHandler(fake)

	e := echo.New()
	payload := `{"username":"zacky","email":"zacky@fluids.dev","password":"Password123!","full_name":"Achmad Zacky"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()

	err := h.Register(e.NewContext(req, rec))
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, rec.Code)

	var body struct {
		Status string `json:"status"`
		Data   struct {
			Token        string `json:"token"`
			RefreshToken string `json:"refresh_token"`
			User         struct {
				ID       string `json:"id"`
				Username string `json:"username"`
				Email    string `json:"email"`
			} `json:"user"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "success", body.Status)
	assert.Equal(t, "jwt-access-token", body.Data.Token)
	assert.Equal(t, "raw-refresh-token", body.Data.RefreshToken)
	assert.Equal(t, "user-1", body.Data.User.ID)
	assert.Equal(t, "zacky@fluids.dev", body.Data.User.Email)
}

// Regresi error mapping: email duplikat harus menghasilkan 409 Conflict (log WARN, bukan ERROR).
func TestRegister_EmailSudahTerdaftar409(t *testing.T) {
	fake := &fakeAuthService{registerErr: userContract.ErrEmailAlreadyExists}
	h := authhttp.NewAuthHandler(fake)

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"email":"dup@fluids.dev"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()

	err := h.Register(e.NewContext(req, rec))
	require.NoError(t, err)
	assert.Equal(t, http.StatusConflict, rec.Code)
}
