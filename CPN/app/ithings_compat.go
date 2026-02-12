package app

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type iThingsLoginReq struct {
	Account   string `json:"account"`
	Password  string `json:"password"`
	LoginType string `json:"loginType"`
}

func IThingsCompatAppInit(router *gin.Engine) {
	router.POST("/api/v1/system/user/login", iThingsLogin)
	router.POST("/api/v1/system/user/resource-read", iThingsUserResourceRead)
	router.POST("/api/v1/system/common/config", iThingsCommonConfig)
	iThingsModuleInit(router)
	router.NoRoute(func(context *gin.Context) {
		if strings.HasPrefix(context.Request.URL.Path, "/api/v1/") {
			iThingsFallback(context)
			return
		}
		context.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "not found"})
	})
}

func iThingsLogin(context *gin.Context) {
	var req iThingsLoginReq
	_ = context.ShouldBindJSON(&req)

	// Local integration mode: return a stable token for frontend joint debugging.
	token := "local-debug-token"
	context.Header("iThings-set-token", token)
	context.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "success",
		"data": gin.H{
			"info": gin.H{
				"userID":   "1",
				"userName": req.Account,
				"nickName": "Local Admin",
				"role":     1,
			},
			"token": gin.H{
				"accessToken":  token,
				"accessExpire": time.Now().Add(24 * time.Hour).Unix(),
				"refreshAfter": time.Now().Add(12 * time.Hour).Unix(),
			},
		},
	})
}

func iThingsUserResourceRead(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "success",
		"data": gin.H{
			"info": gin.H{
				"userID":   "1",
				"userName": "administrator",
				"nickName": "Local Admin",
				"role":     1,
			},
			"menu": []gin.H{
				{
					"id":       2,
					"parentID": 1,
					"name":     "设备管理",
					"path":     "/deviceMangers",
					"icon":     "icon_data_01",
					"order":    1,
				},
				{
					"id":       3,
					"parentID": 2,
					"name":     "产品",
					"path":     "/deviceMangers/product/index",
					"icon":     "icon_data_01",
					"order":    1,
				},
				{
					"id":       4,
					"parentID": 1,
					"name":     "系统管理",
					"path":     "/systemMangers",
					"icon":     "icon_system",
					"order":    2,
				},
				{
					"id":       5,
					"parentID": 4,
					"name":     "用户管理",
					"path":     "/systemMangers/user/index",
					"icon":     "icon_system",
					"order":    1,
				},
			},
			"projects": []gin.H{},
		},
	})
}

func iThingsCommonConfig(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "success",
		"data": gin.H{
			"map": gin.H{
				"mode":      "baidu",
				"accessKey": "",
			},
		},
	})
}

var (
	compatMu      sync.Mutex
	compatData    = map[string][]map[string]any{}
	compatIDCount = 1000
	systemRoles   = []map[string]any{
		{"id": 1, "name": "管理员", "remark": "default", "status": 1, "roleMenuID": []int{1}},
		{"id": 2, "name": "普通用户", "remark": "default", "status": 1, "roleMenuID": []int{1}},
	}
	systemUsers = []map[string]any{
		{"userID": "1", "userName": "administrator", "nickName": "Local Admin", "role": 1, "phone": "", "email": "", "lastIP": "127.0.0.1"},
	}
)

func iThingsFallback(context *gin.Context) {
	path := strings.TrimPrefix(context.Request.URL.Path, "/api/v1/")
	method := context.Request.Method
	var body map[string]any
	_ = context.ShouldBindJSON(&body)

	// keep swagger/docs and non-api paths untouched
	if path == "" || path == "/" || path == context.Request.URL.Path {
		context.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "not found"})
		return
	}

	// If frontend requests /api/v1/** endpoints we haven't implemented yet,
	// return a generic but structured response so joint-debugging can proceed.
	switch {
	case method == http.MethodPost && path == "system/role/index":
		context.JSON(http.StatusOK, gin.H{
			"code": 200,
			"msg":  "success",
			"data": gin.H{
				"total": len(systemRoles),
				"list":  systemRoles,
			},
		})
		return
	case method == http.MethodPost && path == "system/user/index":
		context.JSON(http.StatusOK, gin.H{
			"code": 200,
			"msg":  "success",
			"data": gin.H{
				"total": len(systemUsers),
				"list":  systemUsers,
			},
		})
		return
	case method == http.MethodPost && path == "system/user/create":
		compatIDCount++
		user := map[string]any{
			"userID":    fmt.Sprintf("%d", compatIDCount),
			"userName":  iCompatStr(body["userName"]),
			"nickName":  iCompatStr(body["nickName"]),
			"role":      body["role"],
			"phone":     iCompatStr(body["phone"]),
			"email":     iCompatStr(body["email"]),
			"lastIP":    "127.0.0.1",
			"createdAt": time.Now().UnixMilli(),
		}
		systemUsers = append(systemUsers, user)
		context.JSON(http.StatusOK, gin.H{"code": 200, "msg": "success", "data": gin.H{"userID": user["userID"]}})
		return
	case method == http.MethodPost && path == "system/user/update":
		targetID := iCompatStr(body["userID"])
		for i := range systemUsers {
			if iCompatStr(systemUsers[i]["userID"]) == targetID {
				for k, v := range body {
					if k == "userID" {
						continue
					}
					systemUsers[i][k] = v
				}
				break
			}
		}
		context.JSON(http.StatusOK, gin.H{"code": 200, "msg": "success"})
		return
	case method == http.MethodPost && path == "system/user/delete":
		targetID := iCompatStr(body["userID"])
		filtered := make([]map[string]any, 0, len(systemUsers))
		for _, u := range systemUsers {
			if iCompatStr(u["userID"]) != targetID {
				filtered = append(filtered, u)
			}
		}
		systemUsers = filtered
		context.JSON(http.StatusOK, gin.H{"code": 200, "msg": "success"})
		return
	case method == http.MethodPost && strings.HasSuffix(path, "/captcha"):
		context.JSON(http.StatusOK, gin.H{
			"code": 200,
			"msg":  "success",
			"data": gin.H{
				"codeID": "local-code-id",
				"url":    "",
				"expire": 300,
			},
		})
		return
	case method == http.MethodPost && strings.HasSuffix(path, "/upload-file"):
		context.JSON(http.StatusOK, gin.H{
			"code": 200,
			"msg":  "success",
			"data": gin.H{
				"filePath": "/tmp/local-upload.bin",
				"fileUri":  "/tmp/local-upload.bin",
			},
		})
		return
	case method == http.MethodPost && strings.HasSuffix(path, "/upload-url/create"):
		context.JSON(http.StatusOK, gin.H{
			"filePath":  "/tmp/local-upload.bin",
			"uploadUri": "http://127.0.0.1:8082/local-upload",
		})
		return
	}

	base, action := normalizeCompatPath(path)
	if base == "" || action == "" {
		context.JSON(http.StatusOK, gin.H{"code": 200, "msg": "success", "data": gin.H{}})
		return
	}

	compatMu.Lock()
	defer compatMu.Unlock()

	list := compatData[base]
	switch action {
	case "create", "multi-create":
		compatIDCount++
		item := map[string]any{
			"id":      fmt.Sprintf("%d", compatIDCount),
			"created": time.Now().UnixMilli(),
		}
		for k, v := range body {
			item[k] = v
		}
		list = append(list, item)
		compatData[base] = list
		context.JSON(http.StatusOK, gin.H{
			"code": 200,
			"msg":  "success",
			"data": item,
		})
		return
	case "index":
		context.JSON(http.StatusOK, gin.H{
			"code": 200,
			"msg":  "success",
			"data": gin.H{
				"total": len(list),
				"list":  list,
			},
		})
		return
	case "read", "lastest-read":
		if len(list) == 0 {
			context.JSON(http.StatusOK, gin.H{
				"code": 200,
				"msg":  "success",
				"data": gin.H{},
			})
			return
		}
		context.JSON(http.StatusOK, gin.H{
			"code": 200,
			"msg":  "success",
			"data": list[len(list)-1],
		})
		return
	case "update", "multi-update", "push-all":
		if len(list) > 0 {
			last := list[len(list)-1]
			for k, v := range body {
				last[k] = v
			}
			list[len(list)-1] = last
			compatData[base] = list
			context.JSON(http.StatusOK, gin.H{"code": 200, "msg": "success", "data": last})
			return
		}
		context.JSON(http.StatusOK, gin.H{"code": 200, "msg": "success", "data": gin.H{}})
		return
	case "delete", "multi-delete":
		if len(list) > 0 {
			list = list[:len(list)-1]
			compatData[base] = list
		}
		context.JSON(http.StatusOK, gin.H{"code": 200, "msg": "success"})
		return
	case "count":
		context.JSON(http.StatusOK, gin.H{
			"code": 200,
			"msg":  "success",
			"data": gin.H{"total": len(list)},
		})
		return
	default:
		context.JSON(http.StatusOK, gin.H{"code": 200, "msg": "success", "data": gin.H{}})
	}
}

func normalizeCompatPath(path string) (base string, action string) {
	s := strings.TrimSpace(path)
	s = strings.TrimPrefix(s, "/")
	if s == "" {
		return "", ""
	}
	suffixes := []string{
		"/multi-create",
		"/multi-delete",
		"/multi-update",
		"/lastest-read",
		"/create",
		"/update",
		"/delete",
		"/index",
		"/count",
		"/read",
		"/push-all",
	}
	for _, suffix := range suffixes {
		if strings.HasSuffix(s, suffix) {
			return strings.TrimSuffix(s, suffix), strings.TrimPrefix(suffix, "/")
		}
	}
	return s, "generic"
}

func iCompatStr(v any) string {
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t)
	case float64:
		return fmt.Sprintf("%.0f", t)
	case int:
		return fmt.Sprintf("%d", t)
	case int64:
		return fmt.Sprintf("%d", t)
	default:
		return ""
	}
}
