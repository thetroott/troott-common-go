package middleware

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Role struct {
	ID   primitive.ObjectID `bson:"_id" json:"id"`
	Name string             `bson:"name" json:"name"`
}

func GetRoles(ctx context.Context, database *mongo.Database, names []string) ([]Role, error) {
	if database == nil {
		return nil, fmt.Errorf("database does not exist")
	}
	roles := make([]Role, 0, len(names))
	collection := GetModel(database, "roles")
	for _, name := range names {
		var role Role
		if err := collection.FindOne(ctx, bson.M{"name": name}).Decode(&role); err != nil {
			if err == mongo.ErrNoDocuments {
				continue
			}
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, nil
}

func Authorize(ctx context.Context, allowedRoles []string, userRoles []string, database *mongo.Database) bool {
	roles, err := GetRoles(ctx, database, allowedRoles)
	if err != nil {
		return false
	}
	for _, role := range roles {
		for _, userRole := range userRoles {
			if userRole == role.ID.Hex() || userRole == role.Name {
				return true
			}
		}
	}
	return false
}
