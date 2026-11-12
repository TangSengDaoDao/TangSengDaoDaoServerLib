package wkhttp

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/TangSengDaoDao/TangSengDaoDaoServerLib/common"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTokenCacheInfoJSONKeepsRoleBoundaries(t *testing.T) {
	raw := EncodeTokenCacheInfo("u1", "hacker@superAdmin", "user")
	info, err := ParseTokenCacheInfo(raw)
	require.NoError(t, err)
	require.NotNil(t, info)
	assert.Equal(t, "u1", info.UID)
	assert.Equal(t, "hacker@superAdmin", info.Name)
	assert.Equal(t, "user", info.Role)
}

func TestParseTokenCacheInfoLegacyRoleTokenRejected(t *testing.T) {
	info, err := ParseTokenCacheInfo("u1@hacker@superAdmin@user")
	require.Error(t, err)
	assert.Nil(t, info)
}

func TestParseTokenCacheInfoLegacyUIDAndNameRejected(t *testing.T) {
	info, err := ParseTokenCacheInfo("u1@normal")
	require.Error(t, err)
	assert.Nil(t, info)
}

func TestVisitorCredentialIsolation(t *testing.T) {
	visitor := EncodeVisitorTokenCacheInfo("_vt_one", "name@superAdmin", "app-one")
	for _, tc := range []struct {
		name, raw, appID, path string
		allowVisitors          bool
		want                   int
	}{
		{"legacy forged user", "admin@visitor", "", "/audit", false, http.StatusUnauthorized},
		{"legacy nickname injection", "u1@name@superAdmin@", "", "/audit", false, http.StatusUnauthorized},
		{"visitor denied user route", visitor, "app-one", "/audit", false, http.StatusUnauthorized},
		{"visitor allowed scoped route", visitor, "app-one", "/audit", true, http.StatusOK},
		{"visitor denied other app", visitor, "app-two", "/audit", true, http.StatusUnauthorized},
		{"visitor denied missing app", visitor, "", "/audit", true, http.StatusUnauthorized},
		{"visitor path app", visitor, "", "/widget/app-one", true, http.StatusOK},
		{"visitor conflicting app header", visitor, "app-two", "/widget/app-one", true, http.StatusUnauthorized},
		{"visitor cannot use user UID", EncodeVisitorTokenCacheInfo("admin", "visitor", "app-one"), "app-one", "/audit", true, http.StatusUnauthorized},
		{"user token remains valid", EncodeTokenCacheInfo("admin", "admin", "superAdmin"), "", "/audit", false, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			memory := common.NewMemoryCache()
			require.NoError(t, memory.Set("token:session", tc.raw))
			r := New()
			auth := r.AuthMiddleware(memory, "token:")
			if tc.allowVisitors {
				auth = r.AuthMiddlewareWithVisitors(memory, "token:", "_vt_")
			}
			reached := false
			handler := func(c *Context) { reached = true; c.ResponseOK() }
			r.POST("/audit", auth, handler)
			r.POST("/widget/:app_id", auth, handler)
			req := httptest.NewRequest(http.MethodPost, tc.path, nil)
			req.Header.Set("token", "session")
			req.Header.Set("appid", tc.appID)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			assert.Equal(t, tc.want, w.Code)
			assert.Equal(t, tc.want == http.StatusOK, reached)
		})
	}
}
