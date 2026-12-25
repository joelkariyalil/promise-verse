package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	awsCfg "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/joelkariyalil/promise-verse/internal/config"
	"github.com/joelkariyalil/promise-verse/internal/model"
	"github.com/joelkariyalil/promise-verse/internal/persistance"
	"github.com/joelkariyalil/promise-verse/internal/randgen"
)

const (
	commandVerseFilePath = "verses/command.yaml"
	promiseVerseFilePath = "verses/promise.yaml"
)

//nolint:gochecknoglobals // reused across warm invocations
var (
	versesConfig *config.VersesConfig
	repo         persistance.Repo
)

//nolint:gochecknoinits // one-time setup during cold start
func init() {
	ctx := context.Background()

	tableName := os.Getenv("DYNAMODB_TABLE_NAME")
	if tableName == "" {
		panic("DYNAMODB_TABLE_NAME environment variable is not set")
	}

	var err error
	versesConfig, err = config.InitVersesConfig(context.Background(), config.VersesConfigFS, commandVerseFilePath, promiseVerseFilePath)
	if err != nil {
		panic(err)
	}

	cfg, err := awsCfg.LoadDefaultConfig(ctx)
	if err != nil {
		panic(err)
	}

	dynamoClient := dynamodb.NewFromConfig(cfg)
	repo = persistance.NewDbTable(dynamoClient, tableName)
}

func handler(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	auth := req.RequestContext.Authorizer
	if auth == nil || auth.JWT == nil {
		return errorResponse(ctx, http.StatusUnauthorized, "unauthorized", errors.New("missing JWT"))
	}

	user, err := retrieveUserFromJWT(auth.JWT)
	if err != nil {
		return errorResponse(ctx, http.StatusUnauthorized, "invalid JWT claims", err)
	}

	verses, err := repo.RetrieveUserVerses(ctx, *user)
	if errors.Is(err, persistance.ErrRecordNotFound) {
		verses = model.NewVerses(
			versesConfig.Promise[randgen.GenerateRandIndex(len(versesConfig.Promise))],
			versesConfig.Command[randgen.GenerateRandIndex(len(versesConfig.Command))],
		)
		err = repo.CreateUserVerses(ctx, *user, *verses)
	}
	if err != nil {
		return errorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}

	body, err := json.Marshal(model.NewResponseRequest(time.Now(), *user, *verses))
	if err != nil {
		return errorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(body),
	}, nil
}

func main() {
	lambda.Start(handler)
}

func errorResponse(ctx context.Context, status int, msg string, err error) (events.APIGatewayV2HTTPResponse, error) {
	slog.ErrorContext(ctx, msg, "status", status, "error", err)
	return events.APIGatewayV2HTTPResponse{StatusCode: status, Body: msg}, nil
}

func retrieveUserFromJWT(jwt *events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription) (*model.User, error) {
	emailStr, err := retrieveFieldFromJWT(jwt.Claims, "email")
	if err != nil {
		return nil, err
	}

	nameStr, err := retrieveFieldFromJWT(jwt.Claims, "name")
	if err != nil {
		return nil, err
	}

	return model.NewUser(nameStr, emailStr), nil
}

func retrieveFieldFromJWT(jwt map[string]string, field string) (string, error) {
	value, ok := jwt[field]
	if !ok || value == "" {
		return "", errors.New(field + " claim not available")
	}

	return value, nil
}
