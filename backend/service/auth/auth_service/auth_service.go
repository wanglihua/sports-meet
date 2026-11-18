package auth_service

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"cube/core"
	"cube/domain/auth_domain"
	"cube/domain/pass_res"
	"cube/service/auth/password_service"

	"github.com/doug-martin/goqu/v9"
	"github.com/erni27/imcache"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

const loginUserIdSessionKey = "login_user_id_session_key"

type AuthService interface {
	GetLoginUserId() int64
	IsLogin() bool
	SetLoginUserId(userId int64) error
	Login(loginName string, password string) error
	LoginForRouteTest(loginName string, password string) error
	Logout() error
	ClearAuthCache()                                                   // 重新设置权限时调用，必须调用
	LoadPassResList() (map[int64]bool, error)                          // 登录时建议使用
	ReLoadPassResListForAllCachedUser() error                          // 不常用
	UserHasPassRes(userId int64, passResIdList ...int64) (bool, error) // 常用
	HasPassRes(passResIdList ...int64) (bool, error)                   // 常用
	IsAdminWithoutCache(userId int64) (bool, error)                    // 不常用，不缓存
	IsAdmin(userId int64) (bool, error)                                // 不常用，有缓存
}

func GetAuthService(context *gin.Context) AuthService {
	return &AuthServiceImpl{
		context:         context,
		passwordService: password_service.GetPasswordService(),
	}
}

var _ AuthService = (*AuthServiceImpl)(nil)

type AuthServiceImpl struct {
	context         *gin.Context
	passwordService password_service.PasswordService
}

// GetLoginUserId 获取登录用户Id
func (s *AuthServiceImpl) GetLoginUserId() int64 {
	var session = sessions.Default(s.context)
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
func (s *AuthServiceImpl) IsLogin() bool {
	return s.GetLoginUserId() > 0
}

// SetLoginUserId 设置登录用户Id
func (s *AuthServiceImpl) SetLoginUserId(userId int64) error {
	var session = sessions.Default(s.context)
	session.Set(loginUserIdSessionKey, userId)
	err := session.Save()
	if err != nil {
		logrus.Error(err)
		return err
	}

	return nil
}

func (s *AuthServiceImpl) loginInternal(loginName string, password string) error {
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

	if user.Password != s.passwordService.Encrypt(password, user.Salt) {
		return core.ValidationError("登录名不存在或密码错误")
	}

	err = s.SetLoginUserId(user.Id)
	if err != nil {
		logrus.Error(err)
		return err
	}

	// 记录登录日志
	var ll = auth_domain.UserLoginLogTable()

	var clientIp = s.context.ClientIP()
	var userAgent = s.context.GetHeader("User-Agent")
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

	// 加载授权缓存
	_, err = s.LoadPassResList()
	if err != nil {
		logrus.Error(err)
		return err
	}

	return nil
}

func (s *AuthServiceImpl) Logout() error {
	var err = s.SetLoginUserId(0)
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
func (s *AuthServiceImpl) Login(loginName string, password string) error {
	err := s.checkLoginRateLimit(loginName)
	if err != nil {
		logrus.Error(err)
		return err
	}

	return s.loginInternal(loginName, password)
}

func (s *AuthServiceImpl) LoginForRouteTest(loginName string, password string) error {
	return s.loginInternal(loginName, password)
}

var authCache imcache.Cache[string, bool]

const authCacheExpireTime = time.Hour * 4

func (s *AuthServiceImpl) ClearAuthCache() {
	authCache.RemoveAll() // pass res 和 is admin 的缓存都去掉了
}

func (s *AuthServiceImpl) getUserPassResCacheKey(userId int64, passResId int64) string {
	return fmt.Sprintf("u_p:%d_%d", userId, passResId)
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

func (s *AuthServiceImpl) loadPassResListInternal(userId int64, passResIdList []int64, isAdmin bool) (map[int64]bool, error) {
	authCache.Set(s.getUserAdminCacheKey(userId), isAdmin, imcache.WithExpiration(authCacheExpireTime))

	var passResCount = len(passResIdList)
	result := make(map[int64]bool, passResCount)

	if passResCount == 0 {
		return result, nil
	}

	for _, passResId := range passResIdList {
		result[passResId] = false
	}

	var db = core.GetDb()

	if isAdmin {
		for _, passResId := range passResIdList {
			result[passResId] = true
		}
	} else {
		var gm = auth_domain.GroupMemberTable()
		var gpr = auth_domain.GroupPassResTable()

		var passResIdListFromQueryResult []int64
		var err = db.From(gm).
			InnerJoin(gpr, goqu.On(gm.GroupId.Eq(gpr.GroupId))).
			// Where(goqu.And(gm.UserId.Eq(userId), gpr.PassResId.In(passResIdList))).
			Where(gm.UserId.Eq(userId)).
			Select(gpr.PassResId).
			ScanVals(&passResIdListFromQueryResult)

		if err != nil {
			logrus.Error(err)
			return make(map[int64]bool), err
		}

		for _, passResId := range passResIdListFromQueryResult {
			result[passResId] = true
		}
	}

	for passResId, hasPassRes := range result {
		authCache.Set(s.getUserPassResCacheKey(userId, passResId), hasPassRes, imcache.WithExpiration(authCacheExpireTime))
	}

	return result, nil
}

// LoadPassResList 加载权限列表，也可以当作用户授权缓存加载来使用，可以在登录时调用来加载缓存
func (s *AuthServiceImpl) LoadPassResList() (map[int64]bool, error) {
	userId := s.GetLoginUserId()
	if userId <= 0 {
		return make(map[int64]bool, 0), nil
	}

	var passResIdList = pass_res.GetAllPassResList()
	var isAdmin, err = s.IsAdminWithoutCache(userId)
	if err != nil {
		logrus.Error(err)
		return make(map[int64]bool, 0), err
	}

	return s.loadPassResListInternal(userId, passResIdList, isAdmin)
}

// ReLoadPassResListForAllCachedUser 重新加载所有缓存用户的权限列表
func (s *AuthServiceImpl) ReLoadPassResListForAllCachedUser() error {
	var db = core.GetDb()

	var adminUserIdList = make([]int64, 0)
	var au = auth_domain.AdminUserTable()
	var err = db.From(au).
		Select(au.UserId).
		ScanVals(&adminUserIdList)
	if err != nil {
		logrus.Error(err)
		return err
	}

	userList, err := s.getAllCachedUserList()
	if err != nil {
		logrus.Error(err)
		return err
	}

	var passResIdList = pass_res.GetAllPassResList()
	for _, userId := range userList {
		var isAdmin = slices.Contains(adminUserIdList, userId)
		_, err = s.loadPassResListInternal(userId, passResIdList, isAdmin)
		if err != nil {
			logrus.Error(err)
			return err
		}
	}

	return nil
}

func (s *AuthServiceImpl) userHasPassResId(userId int64, passResId int64) (bool, error) {
	// read from cache
	cacheKey := s.getUserPassResCacheKey(userId, passResId)
	if val, ok := authCache.Get(cacheKey); ok {
		return val, nil
	}

	var hasRes = false

	var isAdmin, err = s.IsAdminWithoutCache(userId)
	if err != nil {
		logrus.Error(err)
		return false, err
	}

	authCache.Set(s.getUserAdminCacheKey(userId), isAdmin, imcache.WithExpiration(authCacheExpireTime))

	if passResId == pass_res.AdminOnly && !isAdmin {
		return false, nil
	}

	if isAdmin {
		hasRes = true
	}

	if !hasRes {
		var db = core.GetDb()
		var gm = auth_domain.GroupMemberTable()
		var gpr = auth_domain.GroupPassResTable()

		var entity auth_domain.GroupMemberEntity
		found, err := db.From(gm).
			InnerJoin(gpr, goqu.On(gm.GroupId.Eq(gpr.GroupId))).
			Where(goqu.And(gm.UserId.Eq(userId), gpr.PassResId.Eq(passResId))).
			Select(gm.All()).
			Limit(1).
			ScanStruct(&entity)

		if err != nil {
			logrus.Error(err)
			return false, err
		}

		if found {
			hasRes = true
		}
	}

	authCache.Set(cacheKey, hasRes, imcache.WithExpiration(authCacheExpireTime))

	// 同时重新加载用户所有授权缓存，前面最上面缓存判断失败的时候，这里才会被执行
	var passResIdList = pass_res.GetAllPassResList()
	_, err = s.loadPassResListInternal(userId, passResIdList, isAdmin)
	if err != nil {
		logrus.Error(err)
		return false, err
	}

	return hasRes, nil
}

func (s *AuthServiceImpl) UserHasPassRes(userId int64, passResIdList ...int64) (bool, error) {
	if len(passResIdList) == 0 {
		return true, nil
	}

	if len(passResIdList) == 1 && passResIdList[0] == pass_res.NoLoginRequired {
		return true, nil
	}

	if userId <= 0 {
		return false, nil
	}

	if len(passResIdList) == 1 && passResIdList[0] == pass_res.LoginRequired {
		return true, nil
	}

	for _, passResId := range passResIdList {
		var hasRes, err = s.userHasPassResId(userId, passResId)
		if err != nil {
			logrus.Error(err)
			return false, err
		}

		if hasRes {
			return true, nil
		}
	}

	return false, nil
}

// HasPassRes 是否有权限
func (s *AuthServiceImpl) HasPassRes(passResIdList ...int64) (bool, error) {
	if len(passResIdList) == 0 {
		return true, nil
	}

	if len(passResIdList) == 1 && passResIdList[0] == pass_res.NoLoginRequired {
		return true, nil
	}

	userId := s.GetLoginUserId()
	if userId <= 0 {
		return false, nil
	}

	if len(passResIdList) == 1 && passResIdList[0] == pass_res.LoginRequired {
		return true, nil
	}

	return s.UserHasPassRes(userId, passResIdList...)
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
