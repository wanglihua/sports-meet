package auth_service

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"cube/core"
	"cube/core/password_encrypt"
	"cube/domain/auth_domain"
	"cube/domain/pass_res"

	"github.com/erni27/imcache"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

const loginUserIdSessionKey = "login_user_id_session_key"

type AuthService interface {
	GetLoginUserId(c *gin.Context) int64
	IsLogin(c *gin.Context) bool
	SetLoginUserId(c *gin.Context, userId int64) error
	Login(c *gin.Context, loginName string, password string) error
	LoginForRouteTest(c *gin.Context, loginName string, password string) error
	Logout(c *gin.Context) error
	ClearAuthCache() // 重新设置权限时调用，必须调用
	HasPassRes(c *gin.Context, passResId int64) (bool, error)
	IsAdminWithoutCache(userId int64) (bool, error) // 不常用，不缓存
	IsAdmin(userId int64) (bool, error)             // 不常用，有缓存
}

func GetAuthService() AuthService {
	return &AuthServiceImpl{}
}

var _ AuthService = (*AuthServiceImpl)(nil)

type AuthServiceImpl struct{}

// GetLoginUserId 获取登录用户Id
func (s *AuthServiceImpl) GetLoginUserId(c *gin.Context) int64 {
	var session = sessions.Default(c)
	var loginUserIdInterface = session.Get(loginUserIdSessionKey)
	if loginUserIdInterface == nil {
		return 0
	}

	if loginUserId, ok := loginUserIdInterface.(int64); ok {
		return loginUserId
	}

	return 0
}

// IsLogin 是否已登录
func (s *AuthServiceImpl) IsLogin(c *gin.Context) bool {
	return s.GetLoginUserId(c) > 0
}

// SetLoginUserId 设置登录用户Id
func (s *AuthServiceImpl) SetLoginUserId(c *gin.Context, userId int64) error {
	var session = sessions.Default(c)
	session.Set(loginUserIdSessionKey, userId)
	err := session.Save()
	if err != nil {
		logrus.Error(err)
		return err
	}

	return nil
}

func (s *AuthServiceImpl) loginInternal(c *gin.Context, loginName string, password string) error {
	var db = core.GetDb()

	var u = auth_domain.UserTable()

	var user struct {
		Id       int64  `db:"id"`
		Password string `db:"password"`
		Salt     string `db:"salt"`
	}

	found, err := db.From(u).
		Where(u.LoginName.Eq(loginName)).
		Select(
			u.Id.As("id"),
			u.Password.As("password"),
			u.Salt.As("salt"),
		).
		ScanStruct(&user)
	if err != nil {
		logrus.Error(err)
		return err
	}

	if !found {
		return core.ValidationError("登录名不存在或密码错误")
	}

	if user.Password != password_encrypt.Encrypt(password, user.Salt) {
		return core.ValidationError("登录名不存在或密码错误")
	}

	err = s.SetLoginUserId(c, user.Id)
	if err != nil {
		logrus.Error(err)
		return err
	}

	// 记录登录日志
	var ll = auth_domain.UserLoginLogTable()

	var clientIp = c.ClientIP()
	var userAgent = c.GetHeader("User-Agent")
	if utf8.RuneCountInString(userAgent) > 280 {
		userAgent = string([]rune(userAgent)[:280])
	}

	_, err = db.SaveNoUpdateTime(ll, core.Record{
		ll.UserId:    user.Id,
		ll.IpAddress: clientIp,
		ll.UserAgent: userAgent,
	})

	if err != nil {
		err = fmt.Errorf("保存用户登录日志错误，%w", err)
		logrus.Error(err)
		return err
	}

	// 更新用户最后登录时间
	_, err = db.Update(u, core.Record{
		u.Id:            user.Id,
		u.LastLoginTime: time.Now(),
	})
	if err != nil {
		return core.HandleError(err)
	}

	return nil
}

func (s *AuthServiceImpl) Logout(c *gin.Context) error {
	var err = s.SetLoginUserId(c, 0)
	if err != nil {
		err = fmt.Errorf("设置登录用户Id为0，发生错误，%w", err)
		logrus.Error(err)
		return err
	}

	return nil
}

var loginTryCache imcache.Cache[string, []time.Time]

func (s *AuthServiceImpl) checkLoginRateLimit(loginName string) error {
	if strings.TrimSpace(loginName) == "" {
		return core.ValidationError("登录名不能为空！")
	}

	const limitSeconds = 60
	const cacheExpireSeconds = limitSeconds * 10
	const limitCount = 5

	key := "user_login_rate_" + loginName

	var loginTimeList []time.Time
	if val, ok := loginTryCache.Get(key); ok {
		loginTimeList = val
	}

	now := time.Now()
	loginTimeList = append(loginTimeList, now)
	loginTryCache.Set(key, loginTimeList, imcache.WithExpiration(time.Second*cacheExpireSeconds))

	if len(loginTimeList) > limitCount*10 {
		// 属于连续长时间频繁尝试，只能再等 cacheExpireSeconds 后重试
		return core.ValidationError("当前用户登录过于频繁，请稍等再重试")
	}

	threshold := now.Add(-time.Second * limitSeconds)
	count := 0
	for _, t := range loginTimeList {
		if !t.Before(threshold) {
			count++
		}
	}

	if count > limitCount {
		return core.ValidationError("当前用户登录过于频繁，请稍等再重试")
	}

	return nil
}

// Login 登录
func (s *AuthServiceImpl) Login(c *gin.Context, loginName string, password string) error {
	err := s.checkLoginRateLimit(loginName)
	if err != nil {
		logrus.Error(err)
		return err
	}

	return s.loginInternal(c, loginName, password)
}

func (s *AuthServiceImpl) LoginForRouteTest(c *gin.Context, loginName string, password string) error {
	return s.loginInternal(c, loginName, password)
}

var authCache imcache.Cache[string, bool]

const authCacheExpireTime = time.Hour * 4

func (s *AuthServiceImpl) ClearAuthCache() {
	authCache.RemoveAll() // pass res 和 is admin 的缓存都去掉了
}

func (s *AuthServiceImpl) HasPassRes(c *gin.Context, passResId int64) (bool, error) {
	if passResId == pass_res.NoLoginRequired {
		return true, nil
	}

	var loginUserId = s.GetLoginUserId(c)
	if passResId == pass_res.LoginRequired {
		if loginUserId <= 0 {
			return false, nil
		}
	}

	if passResId == pass_res.AdminOnly {
		isAdmin, err := s.IsAdmin(loginUserId)
		if err != nil {
			return false, core.HandleError(err)
		}

		if isAdmin == false {
			return false, nil
		}
	}

	return true, nil
}

func (s *AuthServiceImpl) getAllCachedUserList() ([]int64, error) {
	var userList []int64
	var cacheMap = authCache.GetAll()
	for key := range cacheMap {
		// parse the first int64 from the format string "u_p:%d_%d"
		prefix := "u_p:"
		if !strings.HasPrefix(key, prefix) {
			continue
		}

		rest := key[len(prefix):]
		if idx := strings.IndexByte(rest, '_'); idx != -1 {
			rest = rest[:idx]
		}

		userId, err := strconv.ParseInt(rest, 10, 64)
		if err != nil {
			logrus.Error(err)
			return nil, err
		}

		userList = append(userList, userId)
	}

	return userList, nil
}

func (s *AuthServiceImpl) getUserAdminCacheKey(userId int64) string {
	return fmt.Sprintf("u_a:%d", userId)
}

func (s *AuthServiceImpl) IsAdminWithoutCache(userId int64) (bool, error) {
	if userId <= 0 {
		return false, nil
	}

	var db = core.GetDb()
	var au = auth_domain.AdminUserTable()

	var entity auth_domain.AdminUserEntity
	found, err := db.From(au).
		Where(au.UserId.Eq(userId)).
		Select(au.All()).
		Limit(1).
		ScanStruct(&entity)

	if err != nil {
		logrus.Error(err)
		return false, err
	}

	return found, nil
}

// IsAdmin 是否是管理员
func (s *AuthServiceImpl) IsAdmin(userId int64) (bool, error) {
	if userId <= 0 {
		return false, nil
	}

	// read from cache
	cacheKey := s.getUserAdminCacheKey(userId)
	if val, ok := authCache.Get(cacheKey); ok {
		return val, nil
	}

	var isAdmin, err = s.IsAdminWithoutCache(userId)
	if err != nil {
		logrus.Error(err)
		return false, err
	}

	authCache.Set(cacheKey, isAdmin, imcache.WithExpiration(authCacheExpireTime))

	return isAdmin, nil
}
