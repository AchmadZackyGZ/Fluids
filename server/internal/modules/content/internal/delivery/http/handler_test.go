package http_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AchmadZackyGZ/fluids/server/internal/modules/content/contracts"
	contenthttp "github.com/AchmadZackyGZ/fluids/server/internal/modules/content/internal/delivery/http"
	"github.com/AchmadZackyGZ/fluids/server/internal/modules/content/internal/service"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeContentService struct {
	service.ContentService
	post         *contracts.PostDTO
	getErr       error
	updateCalled bool
}

func (f *fakeContentService) GetPostByID(_ context.Context, _ string) (*contracts.PostDTO, error) {
	return f.post, f.getErr
}

func (f *fakeContentService) UpdatePostCaption(_ context.Context, req contracts.UpdatePostCaptionReq) (*contracts.PostDTO, error) {
	f.updateCalled = true
	return &contracts.PostDTO{ID: req.PostID, AuthorID: f.post.AuthorID, Caption: req.Caption}, nil
}

// Regresi IDOR: user-B tidak boleh bisa mengedit caption post milik user-A.
func TestUpdatePostCaption_BukanPemilikDitolak403(t *testing.T) {
	fake := &fakeContentService{post: &contracts.PostDTO{ID: "post-1", AuthorID: "user-A"}}
	h := contenthttp.NewContentHandler(fake)

	e := echo.New()
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/content/posts/post-1", strings.NewReader(`{"caption":"hacked"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("post-1")
	c.Set("user_id", "user-B")

	err := h.UpdatePostCaption(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.False(t, fake.updateCalled, "service UpdatePostCaption TIDAK boleh dipanggil untuk bukan pemilik")
}

func TestUpdatePostCaption_PemilikSukses200(t *testing.T) {
	fake := &fakeContentService{post: &contracts.PostDTO{ID: "post-1", AuthorID: "user-A"}}
	h := contenthttp.NewContentHandler(fake)

	e := echo.New()
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/content/posts/post-1", strings.NewReader(`{"caption":"caption baru"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("post-1")
	c.Set("user_id", "user-A")

	err := h.UpdatePostCaption(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.True(t, fake.updateCalled)
}

// Regresi panic: jika user_id absen di context, handler harus balas 401 (bukan panic).
func TestCreatePost_TanpaUserIDTidakPanic401(t *testing.T) {
	h := contenthttp.NewContentHandler(&fakeContentService{})

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/content/posts", strings.NewReader(`{}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	var err error
	require.NotPanics(t, func() { err = h.CreatePost(c) })
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}
