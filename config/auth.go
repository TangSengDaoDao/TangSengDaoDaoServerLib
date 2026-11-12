package config

import (
	"errors"

	"github.com/TangSengDaoDao/TangSengDaoDaoServerLib/pkg/wkhttp"
)

// Privileged sessions must remain tied to a live, enabled account and its current
// session version. No positive cache is used: revocation takes effect on the next request.
func (c *Context) validatePrivilegedToken(info *wkhttp.TokenCacheInfo) error {
	if info.Role == "" {
		return nil
	}
	if (info.Role != string(wkhttp.Admin) && info.Role != string(wkhttp.SuperAdmin)) || info.AuthVersion == "" {
		return errors.New("invalid privileged credential")
	}
	var count int
	err := c.DB().Select("count(*)").From("user").Where(
		"uid=? AND role=? AND status=1 AND is_destroy=0 AND auth_version=?",
		info.UID, info.Role, info.AuthVersion,
	).LoadOne(&count)
	if err != nil {
		return err
	}
	if count != 1 {
		return errors.New("privileged session revoked")
	}
	return nil
}
