package models

import (
	"LadderCompetitionPlatform/config"
	"context"
	"fmt"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"strings"
)

var Client *mongo.Client

type Demo struct {
	Id   string `json:"id" bson:"_id"`
	Name string `json:"username" bson:"username"`
}

func DBConnectionInit() {
	clientOptions := options.Client().ApplyURI(config.Config.DB.Host)
	username := strings.TrimSpace(config.Config.DB.Username)
	password := strings.TrimSpace(config.Config.DB.Password)

	// Only set auth when both username and password are provided.
	if username != "" && password != "" {
		clientOptions.SetAuth(options.Credential{
			Username: username,
			Password: password,
		})
	}

	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		fmt.Println(err)
	}
	//defer client.Disconnect(context.TODO())

	// 测试连接
	err = client.Ping(context.TODO(), readpref.Primary())
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("connect success!!!")
	}

	Client = client
}
