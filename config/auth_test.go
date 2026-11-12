package config

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/TangSengDaoDao/TangSengDaoDaoServerLib/common"
	"github.com/TangSengDaoDao/TangSengDaoDaoServerLib/pkg/wkhttp"
	"github.com/gocraft/dbr/v2"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
)

func TestSecurityPrivilegedSessionsFollowAccountState(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"password changed", `UPDATE user SET auth_version='new-version'`},
		{"deleted", `DELETE FROM user`},
		{"disabled", `UPDATE user SET status=0`},
		{"destroyed", `UPDATE user SET is_destroy=1`},
		{"demoted", `UPDATE user SET role=''`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			conn, err := dbr.Open("sqlite3", ":memory:", nil)
			require.NoError(t, err)
			defer conn.Close()
			conn.SetMaxOpenConns(1)
			_, err = conn.Exec(`CREATE TABLE user (uid TEXT, role TEXT, status INTEGER, is_destroy INTEGER, auth_version TEXT)`)
			require.NoError(t, err)
			_, err = conn.Exec(`INSERT INTO user VALUES ('u','superAdmin',1,0,'version-one')`)
			require.NoError(t, err)
			ctx := &Context{mySQLSession: conn.NewSession(nil)}
			memory := common.NewMemoryCache()
			for _, token := range []string{"older-login", "latest-login"} {
				require.NoError(t, memory.Set("token:"+token, wkhttp.EncodeUserTokenCacheInfo("u", "Admin", "superAdmin", "version-one")))
			}
			require.NoError(t, memory.Set("token:unversioned", wkhttp.EncodeTokenCacheInfo("u", "Admin", "superAdmin")))
			r := wkhttp.New()
			reached := 0
			r.GET("/protected", r.AuthMiddlewareWithValidator(memory, "token:", "", ctx.validatePrivilegedToken), func(c *wkhttp.Context) {
				reached++
				c.ResponseOK()
			})
			request := func(token string, status int) {
				req := httptest.NewRequest("GET", "/protected", nil)
				req.Header.Set("token", token)
				w := httptest.NewRecorder()
				r.ServeHTTP(w, req)
				require.Equal(t, status, w.Code)
			}
			request("older-login", http.StatusOK)
			request("latest-login", http.StatusOK)
			request("unversioned", http.StatusUnauthorized)
			_, err = conn.Exec(tc.mutation)
			require.NoError(t, err)
			request("older-login", http.StatusUnauthorized)
			request("latest-login", http.StatusUnauthorized)
			require.Equal(t, 2, reached, "revoked requests must never reach the handler")
			// Even recreating the UID must not revive its historical sessions.
			if tc.name == "deleted" {
				_, err = conn.Exec(`INSERT INTO user VALUES ('u','superAdmin',1,0,'version-two')`)
				require.NoError(t, err)
				request("older-login", http.StatusUnauthorized)
			}
		})
	}
}
