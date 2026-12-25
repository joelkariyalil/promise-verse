package persistance

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/joelkariyalil/promise-verse/internal/model"
)

const (
	daysToExpire = 30
	day          = 24 * time.Hour
)

var (
	ErrRecordAlreadyExists = errors.New("record already exists")
	ErrRecordNotFound      = errors.New("record not found")
)

type dynamoDBAPI interface {
	PutItem(ctx context.Context, params *dynamodb.PutItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
	UpdateItem(ctx context.Context, params *dynamodb.UpdateItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error)
}

type DbTable struct {
	dbClient  dynamoDBAPI
	tableName string
}

type Record struct {
	DbKey
	Name           string      `dynamodbav:"name"             json:"name,omitempty"`
	PromiseVerse   model.Verse `dynamodbav:"promise_verse"    json:"promise_verse"`
	CommandVerse   model.Verse `dynamodbav:"command_verse"    json:"command_verse"`
	CreatedAt      int64       `dynamodbav:"created_at"       json:"created_at,omitempty"`
	LastAccessedAt int64       `dynamodbav:"last_accessed_at" json:"last_accessed_at,omitempty"`
	ExpiresAt      int64       `dynamodbav:"expires_at"       json:"expires_at,omitempty"`
}

func NewDbTable(dbClient dynamoDBAPI, tableName string) *DbTable {
	return &DbTable{
		dbClient:  dbClient,
		tableName: tableName,
	}
}

func (d *DbTable) CreateUserVerses(ctx context.Context, user model.User, verses model.Verses) error {
	currentTime := time.Now().Unix()

	rec := Record{
		DbKey:          RecordKey(user),
		Name:           user.Name,
		PromiseVerse:   verses.Promise,
		CommandVerse:   verses.Command,
		CreatedAt:      currentTime,
		LastAccessedAt: currentTime,
		ExpiresAt:      currentTime + int64((daysToExpire * day).Seconds()),
	}

	item, err := attributevalue.MarshalMap(rec)
	if err != nil {
		return err
	}

	condition := expression.AttributeNotExists(expression.Name("PK")).
		Or(expression.Name("expires_at").LessThanEqual(expression.Value(currentTime))) // required as dynamoDB does not immediately remove expired items.

	expr, err := expression.NewBuilder().WithCondition(condition).Build()
	if err != nil {
		return err
	}

	_, err = d.dbClient.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:                 aws.String(d.tableName),
		Item:                      item,
		ConditionExpression:       expr.Condition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	if err != nil {
		if _, ok := errors.AsType[*types.ConditionalCheckFailedException](err); ok {
			return ErrRecordAlreadyExists
		}
		return err
	}

	return nil
}

func (d *DbTable) RetrieveUserVerses(ctx context.Context, user model.User) (*model.Verses, error) {
	key := RecordKey(user)
	currentTime := time.Now().Unix()

	updateExpr := expression.Set(
		expression.Name("last_accessed_at"),
		expression.Value(currentTime),
	)
	conditionExpr := expression.Name("expires_at").GreaterThan(expression.Value(currentTime))

	expr, err := expression.NewBuilder().WithUpdate(updateExpr).
		WithCondition(conditionExpr).
		Build()
	if err != nil {
		return nil, err
	}

	keyItem, err := attributevalue.MarshalMap(key)
	if err != nil {
		return nil, err
	}

	output, err := d.dbClient.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 aws.String(d.tableName),
		Key:                       keyItem,
		UpdateExpression:          expr.Update(),
		ConditionExpression:       expr.Condition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
		ReturnValues:              types.ReturnValueAllNew,
	})
	if err != nil {
		if _, ok := errors.AsType[*types.ConditionalCheckFailedException](err); ok {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	var record Record
	if err := attributevalue.UnmarshalMap(output.Attributes, &record); err != nil {
		return nil, err
	}

	return &model.Verses{
		Promise: record.PromiseVerse,
		Command: record.CommandVerse,
	}, nil
}

func RecordKey(user model.User) DbKey {
	return DbKey{
		PK: "USER#" + user.Email,
		SK: "TIMESTAMP#" + strconv.FormatInt(time.Now().Unix(), 10),
	}
}
