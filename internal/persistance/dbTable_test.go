package persistance_test

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/joelkariyalil/promise-verse/internal/model"
	"github.com/joelkariyalil/promise-verse/internal/persistance"
	"github.com/stretchr/testify/suite"
)

const (
	mockTable     = "mock-table"
	expectedName  = "obama-osama-yomama"
	expectedEmail = "obama_osama_yomama@gmail.com"

	daysToExpire = 30
	day          = 24 * time.Hour
)

type dynamodbMock struct {
	PutItemMock    func(ctx context.Context, params *dynamodb.PutItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
	UpdateItemMock func(ctx context.Context, params *dynamodb.UpdateItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error)
}

func (m *dynamodbMock) PutItem(ctx context.Context, params *dynamodb.PutItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
	return m.PutItemMock(ctx, params, optFns...)
}

func (m *dynamodbMock) UpdateItem(ctx context.Context, params *dynamodb.UpdateItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error) {
	return m.UpdateItemMock(ctx, params, optFns...)
}

type repoSuite struct {
	suite.Suite
	repo       *persistance.DbTable
	testUser   *model.User
	testVerses *model.Verses
}

func (s *repoSuite) SetupTest() {
	s.testUser = model.NewUser(expectedName, expectedEmail)
	s.testVerses = model.NewVerses(
		*model.NewVerse("a1", "a1", "a1", "a1", 1, 1),
		*model.NewVerse("a2", "a2", "a2", "a2", 2, 2),
	)
}

func TestRepoSuite(t *testing.T) {
	suite.Run(t, &repoSuite{})
}

func (s *repoSuite) TestCreateUserVerses() {
	var capturedItem map[string]types.AttributeValue

	dbMock := &dynamodbMock{
		PutItemMock: func(ctx context.Context, params *dynamodb.PutItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
			capturedItem = params.Item
			return &dynamodb.PutItemOutput{}, nil
		},
	}

	s.repo = persistance.NewDbTable(dbMock, mockTable)

	err := s.repo.CreateUserVerses(context.Background(), *s.testUser, *s.testVerses)
	s.Require().NoError(err)

	var rec persistance.Record
	s.Require().NoError(attributevalue.UnmarshalMap(capturedItem, &rec))

	s.Require().Contains(rec.PK, expectedEmail)
	s.Require().Equal(expectedName, rec.Name)
	s.Require().Equal(int64((daysToExpire * day).Seconds()), rec.ExpiresAt-rec.CreatedAt)
	s.Require().Equal(s.testVerses.Promise, rec.PromiseVerse)
	s.Require().Equal(s.testVerses.Command, rec.CommandVerse)
}

func (s *repoSuite) TestRetrieveUserVerses() {
	item, err := attributevalue.MarshalMap(persistance.Record{
		PromiseVerse: s.testVerses.Promise,
		CommandVerse: s.testVerses.Command,
	})
	s.Require().NoError(err)

	var capturedParams *dynamodb.UpdateItemInput
	dbMock := &dynamodbMock{
		UpdateItemMock: func(ctx context.Context, params *dynamodb.UpdateItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error) {
			capturedParams = params
			return &dynamodb.UpdateItemOutput{Attributes: item}, nil
		},
	}

	s.repo = persistance.NewDbTable(dbMock, mockTable)
	rec, err := s.repo.RetrieveUserVerses(context.Background(), *s.testUser)

	s.Require().NoError(err)
	s.Require().Equal(s.testVerses, rec)

	expectedKey, err := attributevalue.MarshalMap(persistance.RecordKey(*s.testUser))
	s.Require().NoError(err)
	s.Require().Equal(expectedKey, capturedParams.Key)
}

func (s *repoSuite) TestRetrieveUserVerses_DoesNotUpdateIfRecIsExpired() {
	dbMock := &dynamodbMock{
		UpdateItemMock: func(ctx context.Context, params *dynamodb.UpdateItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error) {
			return nil, &types.ConditionalCheckFailedException{}
		},
	}

	s.repo = persistance.NewDbTable(dbMock, mockTable)
	rec, err := s.repo.RetrieveUserVerses(context.Background(), *s.testUser)

	s.Require().ErrorIs(err, persistance.ErrRecordNotFound)
	s.Require().Nil(rec)
}

func (s *repoSuite) TestRetrieveUserVerses_UpdatesLastAccessedField() {
	var capturedParams *dynamodb.UpdateItemInput
	dbMock := &dynamodbMock{
		UpdateItemMock: func(ctx context.Context, params *dynamodb.UpdateItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error) {
			capturedParams = params
			return &dynamodb.UpdateItemOutput{}, nil
		},
	}

	s.repo = persistance.NewDbTable(dbMock, mockTable)

	before := time.Now().Unix()
	_, err := s.repo.RetrieveUserVerses(context.Background(), *s.testUser)
	after := time.Now().Unix()
	s.Require().NoError(err)

	expected, err := expression.NewBuilder().
		WithUpdate(expression.Set(expression.Name("last_accessed_at"), expression.Value(before))).
		WithCondition(expression.Name("expires_at").GreaterThan(expression.Value(before))).
		Build()
	s.Require().NoError(err)

	s.Require().Equal(expected.Update(), capturedParams.UpdateExpression)
	s.Require().Equal(expected.Condition(), capturedParams.ConditionExpression)
	s.Require().Equal(expected.Names(), capturedParams.ExpressionAttributeNames)

	s.Require().Len(capturedParams.ExpressionAttributeValues, len(expected.Values()))
	for _, av := range capturedParams.ExpressionAttributeValues {
		var ts int64
		s.Require().NoError(attributevalue.Unmarshal(av, &ts))
		s.Require().GreaterOrEqual(ts, before)
		s.Require().LessOrEqual(ts, after)
	}
}
