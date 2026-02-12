package app

import (
	"LadderCompetitionPlatform/config"
	"LadderCompetitionPlatform/models"
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func iThingsModuleInit(router *gin.Engine) {
	// product
	router.POST("/api/v1/things/product/info/create", productCreate)
	router.POST("/api/v1/things/product/info/delete", productDelete)
	router.POST("/api/v1/things/product/info/index", productIndex)
	router.POST("/api/v1/things/product/info/read", productRead)
	router.POST("/api/v1/things/product/info/update", productUpdate)
	router.POST("/api/v1/things/product/schema/create", productSchemaCreate)
	router.POST("/api/v1/things/product/schema/delete", productSchemaDelete)
	router.POST("/api/v1/things/product/schema/index", productSchemaIndex)
	router.POST("/api/v1/things/product/schema/tsl-import", productSchemaTSLImport)
	router.POST("/api/v1/things/product/schema/tsl-read", productSchemaTSLRead)
	router.POST("/api/v1/things/product/schema/update", productSchemaUpdate)
	router.POST("/api/v1/things/product/custom/read", productCustomRead)
	router.POST("/api/v1/things/product/custom/update", productCustomUpdate)
	router.POST("/api/v1/things/product/remote-config/create", productRemoteConfigCreate)
	router.POST("/api/v1/things/product/remote-config/index", productRemoteConfigIndex)
	router.POST("/api/v1/things/product/remote-config/lastest-read", productRemoteConfigLatestRead)
	router.POST("/api/v1/things/product/remote-config/push-all", productRemoteConfigPushAll)

	// device
	router.POST("/api/v1/things/device/info/count", deviceCount)
	router.POST("/api/v1/things/device/info/create", deviceCreate)
	router.POST("/api/v1/things/device/info/delete", deviceDelete)
	router.POST("/api/v1/things/device/info/index", deviceIndex)
	router.POST("/api/v1/things/device/info/multi-import", deviceMultiImport)
	router.POST("/api/v1/things/device/info/read", deviceRead)
	router.POST("/api/v1/things/device/info/update", deviceUpdate)
	router.POST("/api/v1/things/device/gateway/index", gatewayIndex)
	router.POST("/api/v1/things/device/gateway/multi-create", gatewayMultiCreate)
	router.POST("/api/v1/things/device/gateway/multi-delete", gatewayMultiDelete)

	// group
	router.POST("/api/v1/things/group/info/create", groupCreate)
	router.POST("/api/v1/things/group/info/delete", groupDelete)
	router.POST("/api/v1/things/group/info/index", groupIndex)
	router.POST("/api/v1/things/group/info/read", groupRead)
	router.POST("/api/v1/things/group/info/update", groupUpdate)
	router.POST("/api/v1/things/group/device/index", groupDeviceIndex)
	router.POST("/api/v1/things/group/device/multi-create", groupDeviceMultiCreate)
	router.POST("/api/v1/things/group/device/multi-delete", groupDeviceMultiDelete)

	// rule
	router.POST("/api/v1/things/rule/flow/info/create", flowCreate)
	router.POST("/api/v1/things/rule/flow/info/delete", flowDelete)
	router.POST("/api/v1/things/rule/flow/info/index", flowIndex)
	router.POST("/api/v1/things/rule/flow/info/update", flowUpdate)
	router.POST("/api/v1/things/rule/scene/info/create", sceneCreate)
	router.POST("/api/v1/things/rule/scene/info/delete", sceneDelete)
	router.POST("/api/v1/things/rule/scene/info/index", sceneIndex)
	router.POST("/api/v1/things/rule/scene/info/manually-trigger", sceneManuallyTrigger)
	router.POST("/api/v1/things/rule/scene/info/read", sceneRead)
	router.POST("/api/v1/things/rule/scene/info/update", sceneUpdate)
	router.POST("/api/v1/things/rule/alarm/info/create", alarmCreate)
	router.POST("/api/v1/things/rule/alarm/info/delete", alarmDelete)
	router.POST("/api/v1/things/rule/alarm/info/index", alarmIndex)
	router.POST("/api/v1/things/rule/alarm/info/read", alarmRead)
	router.POST("/api/v1/things/rule/alarm/info/update", alarmUpdate)
	router.POST("/api/v1/things/rule/alarm/scene/delete", alarmSceneDelete)
	router.POST("/api/v1/things/rule/alarm/scene/multi-update", alarmSceneMultiUpdate)
	router.POST("/api/v1/things/rule/alarm/record/index", alarmRecordIndex)
	router.POST("/api/v1/things/rule/alarm/log/index", alarmLogIndex)
	router.POST("/api/v1/things/rule/alarm/deal-record/create", alarmDealRecordCreate)
	router.POST("/api/v1/things/rule/alarm/deal-record/index", alarmDealRecordIndex)
}

func iColl(name string) *mongo.Collection {
	return models.Client.Database(config.Config.DB.Name).Collection("ithings_" + name)
}

func iOK(c *gin.Context, data any) {
	c.JSON(200, gin.H{"code": 200, "msg": "success", "data": data})
}

func iErr(c *gin.Context, msg string) {
	c.JSON(500, gin.H{"code": 500, "msg": msg})
}

func iBindMap(c *gin.Context) map[string]any {
	body := map[string]any{}
	_ = c.ShouldBindJSON(&body)
	return body
}

func iStr(v any) string {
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

func iInt(v any) int64 {
	switch t := v.(type) {
	case float64:
		return int64(t)
	case int64:
		return t
	case int:
		return int64(t)
	case string:
		var n int64
		_, _ = fmt.Sscanf(t, "%d", &n)
		return n
	default:
		return 0
	}
}

func iMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return map[string]any{}
}

func iNowStr() string {
	return fmt.Sprintf("%d", time.Now().UnixMilli())
}

func iPage(body map[string]any) (int64, int64) {
	page := int64(1)
	size := int64(10)
	p := iMap(body["page"])
	if p != nil {
		if x := iInt(p["page"]); x > 0 {
			page = x
		}
		if x := iInt(p["size"]); x > 0 {
			size = x
		}
	}
	return page, size
}

func iSeq(key string) int64 {
	ctx := context.Background()
	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	update := bson.M{"$inc": bson.M{"seq": 1}}
	var out struct {
		Seq int64 `bson:"seq"`
	}
	_ = iColl("seq").FindOneAndUpdate(ctx, bson.M{"_id": key}, update, opts).Decode(&out)
	if out.Seq == 0 {
		out.Seq = time.Now().UnixMilli()
	}
	return out.Seq
}

func iFindMany(name string, filter bson.M, body map[string]any) ([]bson.M, int64, error) {
	ctx := context.Background()
	page, size := iPage(body)
	total, err := iColl(name).CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	opts := options.Find().SetSkip((page - 1) * size).SetLimit(size).SetSort(bson.M{"_id": -1})
	cur, err := iColl(name).Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cur.Close(ctx)
	list := make([]bson.M, 0)
	for cur.Next(ctx) {
		var row bson.M
		if cur.Decode(&row) == nil {
			delete(row, "_id")
			list = append(list, row)
		}
	}
	return list, total, nil
}

func iRegex(v string) bson.M {
	return bson.M{"$regex": v, "$options": "i"}
}

// ---------------- product ----------------

func productCreate(c *gin.Context) {
	body := iBindMap(c)
	productID := iStr(body["productID"])
	if productID == "" {
		// Frontend default mode is "auto-generate productID".
		productID = genProductID()
		body["productID"] = productID
	}
	body["productID"] = productID
	if iStr(body["createdTime"]) == "" {
		body["createdTime"] = iNowStr()
	}
	if iStr(body["secret"]) == "" {
		body["secret"] = genSecret()
	}
	// Frontend uses "description", backend detail uses "desc".
	if iStr(body["desc"]) == "" && iStr(body["description"]) != "" {
		body["desc"] = iStr(body["description"])
	}
	ctx := context.Background()
	cnt, _ := iColl("products").CountDocuments(ctx, bson.M{"productID": productID, "deleted": bson.M{"$ne": true}})
	if cnt > 0 {
		iErr(c, "product already exists")
		return
	}
	body["deleted"] = false
	_, err := iColl("products").InsertOne(ctx, body)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{})
}

func productDelete(c *gin.Context) {
	body := iBindMap(c)
	productID := iStr(body["productID"])
	_, err := iColl("products").UpdateOne(context.Background(), bson.M{"productID": productID}, bson.M{"$set": bson.M{"deleted": true}})
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{})
}

func productIndex(c *gin.Context) {
	body := iBindMap(c)
	filter := bson.M{"deleted": bson.M{"$ne": true}}
	if v := iStr(body["productName"]); v != "" {
		filter["productName"] = iRegex(v)
	}
	if v := iInt(body["deviceType"]); v > 0 {
		filter["deviceType"] = v
	}
	if ids, ok := body["productIDs"].([]any); ok && len(ids) > 0 {
		arr := []string{}
		for _, x := range ids {
			if s := iStr(x); s != "" {
				arr = append(arr, s)
			}
		}
		if len(arr) > 0 {
			filter["productID"] = bson.M{"$in": arr}
		}
	}
	list, total, err := iFindMany("products", filter, body)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{"list": list, "total": total, "num": len(list)})
}

func productRead(c *gin.Context) {
	body := iBindMap(c)
	var out bson.M
	err := iColl("products").FindOne(context.Background(), bson.M{"productID": iStr(body["productID"]), "deleted": bson.M{"$ne": true}}).Decode(&out)
	if err != nil {
		iErr(c, "product not found")
		return
	}
	delete(out, "_id")
	iOK(c, out)
}

func productUpdate(c *gin.Context) {
	body := iBindMap(c)
	productID := iStr(body["productID"])
	delete(body, "_id")
	_, err := iColl("products").UpdateOne(context.Background(), bson.M{"productID": productID, "deleted": bson.M{"$ne": true}}, bson.M{"$set": body})
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{})
}

func productSchemaCreate(c *gin.Context) {
	body := iBindMap(c)
	key := fmt.Sprintf("%s:%d:%s", iStr(body["productID"]), iInt(body["type"]), iStr(body["identifier"]))
	body["key"] = key
	body["updatedTime"] = iNowStr()
	_, err := iColl("product_schema").UpdateOne(context.Background(), bson.M{"key": key}, bson.M{"$set": body}, options.Update().SetUpsert(true))
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{})
}

func productSchemaDelete(c *gin.Context) {
	body := iBindMap(c)
	key := fmt.Sprintf("%s:%d:%s", iStr(body["productID"]), iInt(body["type"]), iStr(body["identifier"]))
	_, err := iColl("product_schema").DeleteOne(context.Background(), bson.M{"key": key})
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{})
}

func productSchemaIndex(c *gin.Context) {
	body := iBindMap(c)
	filter := bson.M{"productID": iStr(body["productID"])}
	if v := iInt(body["type"]); v > 0 {
		filter["type"] = v
	}
	if v := iInt(body["tag"]); v > 0 {
		filter["tag"] = v
	}
	list, total, err := iFindMany("product_schema", filter, body)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{"list": list, "total": total})
}

func productSchemaTSLImport(c *gin.Context) {
	body := iBindMap(c)
	productID := iStr(body["productID"])
	tsl := iStr(body["tsl"])
	_, err := iColl("product_tsl").UpdateOne(context.Background(), bson.M{"productID": productID}, bson.M{"$set": bson.M{"productID": productID, "tsl": tsl}}, options.Update().SetUpsert(true))
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{})
}

func productSchemaTSLRead(c *gin.Context) {
	body := iBindMap(c)
	var out bson.M
	err := iColl("product_tsl").FindOne(context.Background(), bson.M{"productID": iStr(body["productID"])}).Decode(&out)
	if err != nil {
		c.JSON(200, gin.H{"data": gin.H{}, "tsl": "{}"})
		return
	}
	c.JSON(200, gin.H{"data": out, "tsl": iStr(out["tsl"])})
}

func productSchemaUpdate(c *gin.Context) {
	productSchemaCreate(c)
}

func productCustomRead(c *gin.Context) {
	body := iBindMap(c)
	var out bson.M
	err := iColl("product_custom").FindOne(context.Background(), bson.M{"productID": iStr(body["productID"])}).Decode(&out)
	if err != nil {
		iOK(c, gin.H{"productID": iStr(body["productID"]), "transformScript": "", "scriptLang": 1, "customTopic": ""})
		return
	}
	delete(out, "_id")
	iOK(c, out)
}

func productCustomUpdate(c *gin.Context) {
	body := iBindMap(c)
	productID := iStr(body["productID"])
	_, err := iColl("product_custom").UpdateOne(context.Background(), bson.M{"productID": productID}, bson.M{"$set": body}, options.Update().SetUpsert(true))
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{})
}

func productRemoteConfigCreate(c *gin.Context) {
	body := iBindMap(c)
	body["id"] = iSeq("remote_config")
	body["createTime"] = iNowStr()
	_, err := iColl("product_remote_config").InsertOne(context.Background(), body)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{})
}

func productRemoteConfigIndex(c *gin.Context) {
	body := iBindMap(c)
	filter := bson.M{"productID": iStr(body["productID"])}
	list, total, err := iFindMany("product_remote_config", filter, body)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{"list": list, "total": total})
}

func productRemoteConfigLatestRead(c *gin.Context) {
	body := iBindMap(c)
	filter := bson.M{"productID": iStr(body["productID"])}
	opts := options.FindOne().SetSort(bson.M{"id": -1})
	var out bson.M
	err := iColl("product_remote_config").FindOne(context.Background(), filter, opts).Decode(&out)
	if err != nil {
		iOK(c, gin.H{"productID": iStr(body["productID"]), "content": "{}", "createTime": iNowStr(), "createdTime": iNowStr()})
		return
	}
	if _, ok := out["createdTime"]; !ok {
		out["createdTime"] = out["createTime"]
	}
	delete(out, "_id")
	iOK(c, out)
}

func productRemoteConfigPushAll(c *gin.Context) {
	iOK(c, gin.H{})
}

// ---------------- device ----------------

func deviceCreate(c *gin.Context) {
	body := iBindMap(c)
	productID := iStr(body["productID"])
	deviceName := iStr(body["deviceName"])
	if productID == "" || deviceName == "" {
		iErr(c, "productID and deviceName required")
		return
	}
	body["productID"] = productID
	body["deviceName"] = deviceName
	body["key"] = productID + ":" + deviceName
	if iStr(body["createdTime"]) == "" {
		body["createdTime"] = iNowStr()
	}
	if body["isOnline"] == nil {
		body["isOnline"] = int64(1)
	}
	body["deleted"] = false
	_, err := iColl("devices").UpdateOne(context.Background(), bson.M{"key": body["key"]}, bson.M{"$setOnInsert": body}, options.Update().SetUpsert(true))
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{})
}

func deviceDelete(c *gin.Context) {
	body := iBindMap(c)
	key := iStr(body["productID"]) + ":" + iStr(body["deviceName"])
	_, err := iColl("devices").UpdateOne(context.Background(), bson.M{"key": key}, bson.M{"$set": bson.M{"deleted": true}})
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{})
}

func deviceIndex(c *gin.Context) {
	body := iBindMap(c)
	filter := bson.M{"deleted": bson.M{"$ne": true}}
	if v := iStr(body["productID"]); v != "" {
		filter["productID"] = v
	}
	if v := iStr(body["deviceName"]); v != "" {
		filter["deviceName"] = iRegex(v)
	}
	if v := iStr(body["deviceAlias"]); v != "" {
		filter["deviceAlias"] = iRegex(v)
	}
	if v := iInt(body["isOnline"]); v > 0 {
		filter["isOnline"] = v
	}
	list, total, err := iFindMany("devices", filter, body)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{"list": list, "total": total, "num": len(list)})
}

func deviceRead(c *gin.Context) {
	body := iBindMap(c)
	key := iStr(body["productID"]) + ":" + iStr(body["deviceName"])
	var out bson.M
	err := iColl("devices").FindOne(context.Background(), bson.M{"key": key, "deleted": bson.M{"$ne": true}}).Decode(&out)
	if err != nil {
		iErr(c, "device not found")
		return
	}
	delete(out, "_id")
	iOK(c, out)
}

func deviceUpdate(c *gin.Context) {
	body := iBindMap(c)
	key := iStr(body["productID"]) + ":" + iStr(body["deviceName"])
	body["key"] = key
	_, err := iColl("devices").UpdateOne(context.Background(), bson.M{"key": key, "deleted": bson.M{"$ne": true}}, bson.M{"$set": body})
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{})
}

func deviceCount(c *gin.Context) {
	ctx := context.Background()
	filter := bson.M{"deleted": bson.M{"$ne": true}}
	totalOnline, _ := iColl("devices").CountDocuments(ctx, bson.M{"deleted": bson.M{"$ne": true}, "isOnline": 2})
	totalOffline, _ := iColl("devices").CountDocuments(ctx, bson.M{"deleted": bson.M{"$ne": true}, "isOnline": 1})
	deviceTypeCount := map[string]int64{"device": 0, "gateway": 0, "subset": 0, "unknown": 0}
	cur, _ := iColl("devices").Find(ctx, filter)
	defer func() {
		if cur != nil {
			cur.Close(ctx)
		}
	}()
	for cur != nil && cur.Next(ctx) {
		var row bson.M
		if cur.Decode(&row) != nil {
			continue
		}
		productID := iStr(row["productID"])
		var p bson.M
		if iColl("products").FindOne(ctx, bson.M{"productID": productID, "deleted": bson.M{"$ne": true}}).Decode(&p) == nil {
			switch iInt(p["deviceType"]) {
			case 1:
				deviceTypeCount["device"]++
			case 2:
				deviceTypeCount["gateway"]++
			case 3:
				deviceTypeCount["subset"]++
			default:
				deviceTypeCount["unknown"]++
			}
		}
	}
	iOK(c, gin.H{
		"deviceCount":     gin.H{"online": totalOnline, "offline": totalOffline, "inactive": 0, "unknown": 0},
		"deviceTypeCount": deviceTypeCount,
	})
}

func deviceMultiImport(c *gin.Context) {
	iOK(c, gin.H{
		"total":   0,
		"errdata": []gin.H{},
		"headers": gin.H{
			"row": "row", "productName": "productName", "deviceName": "deviceName", "logLevel": "logLevel", "tags": "tags", "position": "position", "address": "address", "tips": "tips",
		},
	})
}

func gatewayMultiCreate(c *gin.Context) {
	body := iBindMap(c)
	list, _ := body["list"].([]any)
	gp := iStr(body["gateWayProductID"])
	gn := iStr(body["gateWaydeviceName"])
	ctx := context.Background()
	for _, v := range list {
		item := iMap(v)
		p := iStr(item["productID"])
		d := iStr(item["deviceName"])
		key := fmt.Sprintf("%s:%s:%s:%s", gp, gn, p, d)
		doc := bson.M{"key": key, "gateWayProductID": gp, "gateWaydeviceName": gn, "productID": p, "deviceName": d}
		_, _ = iColl("gateway_devices").UpdateOne(ctx, bson.M{"key": key}, bson.M{"$setOnInsert": doc}, options.Update().SetUpsert(true))
	}
	iOK(c, gin.H{})
}

func gatewayMultiDelete(c *gin.Context) {
	body := iBindMap(c)
	list, _ := body["list"].([]any)
	gp := iStr(body["gateWayProductID"])
	gn := iStr(body["gateWaydeviceName"])
	ctx := context.Background()
	for _, v := range list {
		item := iMap(v)
		p := iStr(item["productID"])
		d := iStr(item["deviceName"])
		key := fmt.Sprintf("%s:%s:%s:%s", gp, gn, p, d)
		_, _ = iColl("gateway_devices").DeleteOne(ctx, bson.M{"key": key})
	}
	iOK(c, gin.H{})
}

func gatewayIndex(c *gin.Context) {
	body := iBindMap(c)
	gp := iStr(body["gateWayProductID"])
	gn := iStr(body["gateWaydeviceName"])
	filter := bson.M{"gateWayProductID": gp, "gateWaydeviceName": gn}
	links, _, err := iFindMany("gateway_devices", filter, body)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	list := []bson.M{}
	for _, link := range links {
		key := iStr(link["productID"]) + ":" + iStr(link["deviceName"])
		var dev bson.M
		if iColl("devices").FindOne(context.Background(), bson.M{"key": key, "deleted": bson.M{"$ne": true}}).Decode(&dev) == nil {
			delete(dev, "_id")
			list = append(list, dev)
		}
	}
	iOK(c, gin.H{"list": list, "total": len(list)})
}

// ---------------- group ----------------

func groupCreate(c *gin.Context) {
	body := iBindMap(c)
	if iStr(body["groupID"]) == "" {
		body["groupID"] = fmt.Sprintf("%d", iSeq("group"))
	}
	if iStr(body["parentID"]) == "" {
		body["parentID"] = "1"
	}
	if iStr(body["createdTime"]) == "" {
		body["createdTime"] = iNowStr()
	}
	body["deleted"] = false
	_, err := iColl("groups").InsertOne(context.Background(), body)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{})
}

func groupDelete(c *gin.Context) {
	body := iBindMap(c)
	groupID := iStr(body["groupID"])
	_, err := iColl("groups").UpdateOne(context.Background(), bson.M{"groupID": groupID}, bson.M{"$set": bson.M{"deleted": true}})
	if err != nil {
		iErr(c, err.Error())
		return
	}
	_, _ = iColl("group_devices").DeleteMany(context.Background(), bson.M{"groupID": groupID})
	iOK(c, gin.H{})
}

func groupIndex(c *gin.Context) {
	body := iBindMap(c)
	filter := bson.M{"deleted": bson.M{"$ne": true}}
	if v := iStr(body["parentID"]); v != "" {
		filter["parentID"] = v
	}
	if v := iStr(body["productID"]); v != "" {
		filter["productID"] = v
	}
	if v := iStr(body["groupName"]); v != "" {
		filter["groupName"] = iRegex(v)
	}
	list, total, err := iFindMany("groups", filter, body)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{"list": list, "total": total, "num": len(list)})
}

func groupRead(c *gin.Context) {
	body := iBindMap(c)
	var out bson.M
	err := iColl("groups").FindOne(context.Background(), bson.M{"groupID": iStr(body["groupID"]), "deleted": bson.M{"$ne": true}}).Decode(&out)
	if err != nil {
		iErr(c, "group not found")
		return
	}
	delete(out, "_id")
	iOK(c, out)
}

func groupUpdate(c *gin.Context) {
	body := iBindMap(c)
	groupID := iStr(body["groupID"])
	_, err := iColl("groups").UpdateOne(context.Background(), bson.M{"groupID": groupID, "deleted": bson.M{"$ne": true}}, bson.M{"$set": body})
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{})
}

func groupDeviceMultiCreate(c *gin.Context) {
	body := iBindMap(c)
	groupID := iStr(body["groupID"])
	list, _ := body["list"].([]any)
	ctx := context.Background()
	for _, v := range list {
		item := iMap(v)
		p := iStr(item["productID"])
		d := iStr(item["deviceName"])
		key := groupID + ":" + p + ":" + d
		doc := bson.M{"key": key, "groupID": groupID, "productID": p, "deviceName": d}
		_, _ = iColl("group_devices").UpdateOne(ctx, bson.M{"key": key}, bson.M{"$setOnInsert": doc}, options.Update().SetUpsert(true))
	}
	iOK(c, gin.H{})
}

func groupDeviceMultiDelete(c *gin.Context) {
	body := iBindMap(c)
	groupID := iStr(body["groupID"])
	list, _ := body["list"].([]any)
	ctx := context.Background()
	for _, v := range list {
		item := iMap(v)
		p := iStr(item["productID"])
		d := iStr(item["deviceName"])
		key := groupID + ":" + p + ":" + d
		_, _ = iColl("group_devices").DeleteOne(ctx, bson.M{"key": key})
	}
	iOK(c, gin.H{})
}

func groupDeviceIndex(c *gin.Context) {
	body := iBindMap(c)
	groupID := iStr(body["groupID"])
	filter := bson.M{"groupID": groupID}
	links, _, err := iFindMany("group_devices", filter, body)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	list := []bson.M{}
	for _, link := range links {
		key := iStr(link["productID"]) + ":" + iStr(link["deviceName"])
		var dev bson.M
		if iColl("devices").FindOne(context.Background(), bson.M{"key": key, "deleted": bson.M{"$ne": true}}).Decode(&dev) == nil {
			delete(dev, "_id")
			list = append(list, dev)
		}
	}
	iOK(c, gin.H{"list": list})
}

// ---------------- rule ----------------

func flowCreate(c *gin.Context) {
	body := iBindMap(c)
	if iStr(body["ruleID"]) == "" {
		body["ruleID"] = fmt.Sprintf("%d", iSeq("flow"))
	}
	body["updatedTime"] = iNowStr()
	_, err := iColl("rule_flow").UpdateOne(context.Background(), bson.M{"ruleID": iStr(body["ruleID"])}, bson.M{"$set": body}, options.Update().SetUpsert(true))
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{})
}

func flowDelete(c *gin.Context) {
	body := iBindMap(c)
	_, err := iColl("rule_flow").DeleteOne(context.Background(), bson.M{"ruleID": iStr(body["ruleID"])})
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{})
}

func flowIndex(c *gin.Context) {
	body := iBindMap(c)
	list, _, err := iFindMany("rule_flow", bson.M{}, body)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{"list": list})
}

func flowUpdate(c *gin.Context) {
	flowCreate(c)
}

func sceneCreate(c *gin.Context) {
	body := iBindMap(c)
	if iInt(body["id"]) == 0 {
		body["id"] = iSeq("scene")
	}
	_, err := iColl("rule_scene").UpdateOne(context.Background(), bson.M{"id": iInt(body["id"])}, bson.M{"$set": body}, options.Update().SetUpsert(true))
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{"id": iInt(body["id"])})
}

func sceneDelete(c *gin.Context) {
	body := iBindMap(c)
	id := iInt(body["id"])
	_, err := iColl("rule_scene").DeleteOne(context.Background(), bson.M{"id": id})
	if err != nil {
		iErr(c, err.Error())
		return
	}
	_, _ = iColl("alarm_scene").DeleteMany(context.Background(), bson.M{"sceneID": id})
	iOK(c, gin.H{})
}

func sceneIndex(c *gin.Context) {
	body := iBindMap(c)
	filter := bson.M{}
	if v := iStr(body["name"]); v != "" {
		filter["name"] = iRegex(v)
	}
	if v := iInt(body["state"]); v > 0 {
		filter["status"] = v
	}
	if v := iStr(body["triggerType"]); v != "" {
		filter["triggerType"] = v
	}
	list, total, err := iFindMany("rule_scene", filter, body)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{"list": list, "total": total})
}

func sceneRead(c *gin.Context) {
	body := iBindMap(c)
	var out bson.M
	err := iColl("rule_scene").FindOne(context.Background(), bson.M{"id": iInt(body["id"])}).Decode(&out)
	if err != nil {
		iErr(c, "scene not found")
		return
	}
	delete(out, "_id")
	iOK(c, out)
}

func sceneUpdate(c *gin.Context) {
	sceneCreate(c)
}

func sceneManuallyTrigger(c *gin.Context) {
	body := iBindMap(c)
	sceneID := iInt(body["id"])
	var scene bson.M
	_ = iColl("rule_scene").FindOne(context.Background(), bson.M{"id": sceneID}).Decode(&scene)
	linksCur, _ := iColl("alarm_scene").Find(context.Background(), bson.M{"sceneID": sceneID})
	created := int64(0)
	for linksCur != nil && linksCur.Next(context.Background()) {
		var link bson.M
		_ = linksCur.Decode(&link)
		alarmID := iInt(link["alarmID"])
		created++
		recID := iSeq("alarm_record")
		rec := bson.M{
			"id":          recID,
			"dealState":   1,
			"alarmID":     alarmID,
			"triggerType": 3,
			"productID":   "",
			"deviceName":  "",
			"sceneName":   iStr(scene["name"]),
			"sceneID":     sceneID,
			"level":       1,
			"lastAlarm":   iNowStr(),
			"createdTime": iNowStr(),
		}
		_, _ = iColl("alarm_record").InsertOne(context.Background(), rec)
		log := bson.M{
			"id":            iSeq("alarm_log"),
			"desc":          "manually triggered",
			"createdTime":   iNowStr(),
			"alarmRecordID": recID,
			"serial":        fmt.Sprintf("SER-%d", recID),
			"sceneName":     iStr(scene["name"]),
			"sceneID":       sceneID,
		}
		_, _ = iColl("alarm_log").InsertOne(context.Background(), log)
	}
	if linksCur != nil {
		linksCur.Close(context.Background())
	}
	iOK(c, gin.H{"created": created})
}

func alarmCreate(c *gin.Context) {
	body := iBindMap(c)
	if iInt(body["id"]) == 0 {
		body["id"] = iSeq("alarm")
	}
	if iInt(body["createdTime"]) == 0 {
		body["createdTime"] = iSeq("time")
	}
	_, err := iColl("rule_alarm").UpdateOne(context.Background(), bson.M{"id": iInt(body["id"])}, bson.M{"$set": body}, options.Update().SetUpsert(true))
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{"id": iInt(body["id"])})
}

func alarmDelete(c *gin.Context) {
	body := iBindMap(c)
	id := iInt(body["id"])
	_, err := iColl("rule_alarm").DeleteOne(context.Background(), bson.M{"id": id})
	if err != nil {
		iErr(c, err.Error())
		return
	}
	_, _ = iColl("alarm_scene").DeleteMany(context.Background(), bson.M{"alarmID": id})
	iOK(c, gin.H{})
}

func alarmIndex(c *gin.Context) {
	body := iBindMap(c)
	filter := bson.M{}
	if v := iStr(body["name"]); v != "" {
		filter["name"] = iRegex(v)
	}
	if ids, ok := body["alarmIDs"].([]any); ok && len(ids) > 0 {
		arr := []int64{}
		for _, x := range ids {
			arr = append(arr, iInt(x))
		}
		filter["id"] = bson.M{"$in": arr}
	}
	list, total, err := iFindMany("rule_alarm", filter, body)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{"list": list, "total": total, "num": len(list)})
}

func alarmRead(c *gin.Context) {
	body := iBindMap(c)
	var out bson.M
	err := iColl("rule_alarm").FindOne(context.Background(), bson.M{"id": iInt(body["id"])}).Decode(&out)
	if err != nil {
		iErr(c, "alarm not found")
		return
	}
	delete(out, "_id")
	iOK(c, out)
}

func alarmUpdate(c *gin.Context) {
	alarmCreate(c)
}

func alarmSceneDelete(c *gin.Context) {
	body := iBindMap(c)
	_, err := iColl("alarm_scene").DeleteOne(context.Background(), bson.M{"alarmID": iInt(body["alarmID"]), "sceneID": iInt(body["sceneID"])})
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{})
}

func alarmSceneMultiUpdate(c *gin.Context) {
	body := iBindMap(c)
	alarmID := iInt(body["alarmID"])
	_, _ = iColl("alarm_scene").DeleteMany(context.Background(), bson.M{"alarmID": alarmID})
	sceneIDs, _ := body["sceneIDs"].([]any)
	for _, s := range sceneIDs {
		_, _ = iColl("alarm_scene").InsertOne(context.Background(), bson.M{"alarmID": alarmID, "sceneID": iInt(s)})
	}
	iOK(c, gin.H{})
}

func alarmRecordIndex(c *gin.Context) {
	body := iBindMap(c)
	filter := bson.M{}
	if v := iInt(body["alarmID"]); v > 0 {
		filter["alarmID"] = v
	}
	list, total, err := iFindMany("alarm_record", filter, body)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	if total == 0 {
		logs, _, _ := iFindMany("alarm_log", bson.M{}, map[string]any{"page": map[string]any{"page": 1, "size": 200}})
		rebuild := make([]bson.M, 0)
		for _, lg := range logs {
			rebuild = append(rebuild, bson.M{
				"id":          lg["alarmRecordID"],
				"dealState":   1,
				"alarmID":     0,
				"sceneID":     lg["sceneID"],
				"sceneName":   lg["sceneName"],
				"level":       1,
				"lastAlarm":   lg["createdTime"],
				"createdTime": lg["createdTime"],
			})
		}
		list = rebuild
		total = int64(len(rebuild))
	}
	iOK(c, gin.H{"list": list, "total": total, "num": len(list)})
}

func alarmLogIndex(c *gin.Context) {
	body := iBindMap(c)
	filter := bson.M{"alarmRecordID": iInt(body["alarmRecordID"])}
	list, total, err := iFindMany("alarm_log", filter, body)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{"list": list, "total": total, "num": len(list)})
}

func alarmDealRecordCreate(c *gin.Context) {
	body := iBindMap(c)
	doc := bson.M{
		"id":            iSeq("alarm_deal"),
		"createdTime":   iSeq("time"),
		"alarmRecordID": iInt(body["alarmRecordID"]),
		"result":        iStr(body["result"]),
		"type":          1,
		"alarmTime":     iSeq("time"),
	}
	_, err := iColl("alarm_deal_record").InsertOne(context.Background(), doc)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	_, _ = iColl("alarm_record").UpdateOne(context.Background(), bson.M{"id": iInt(body["alarmRecordID"])}, bson.M{"$set": bson.M{"dealState": 2}})
	iOK(c, gin.H{})
}

func alarmDealRecordIndex(c *gin.Context) {
	body := iBindMap(c)
	filter := bson.M{}
	if v := iInt(body["alarmRecordID"]); v > 0 {
		filter["alarmRecordID"] = v
	}
	list, total, err := iFindMany("alarm_deal_record", filter, body)
	if err != nil {
		iErr(c, err.Error())
		return
	}
	iOK(c, gin.H{"list": list, "total": total, "num": len(list)})
}

func genProductID() string {
	const chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	seed := iSeq("product_id")
	out := make([]byte, 11)
	for i := 10; i >= 0; i-- {
		out[i] = chars[seed%62]
		seed /= 62
	}
	return string(out)
}

func genSecret() string {
	const chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	out := make([]byte, 24)
	for i := range out {
		out[i] = chars[r.Intn(len(chars))]
	}
	return string(out)
}
