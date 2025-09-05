// pkg/auth/auth.go
package auth

import (
    "context"
    "encoding/json"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
    "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
    "github.com/aws/aws-lambda-go/events"
)

type SignUpRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

func SignUp(client *cognitoidentityprovider.Client, req events.APIGatewayProxyRequest, userPoolClientID string) (events.APIGatewayProxyResponse, error) {
    var signUpReq SignUpRequest
    if err := json.Unmarshal([]byte(req.Body), &signUpReq); err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 400,
            Body:       `{"error": "Invalid request body"}`,
        }, nil
    }

    input := &cognitoidentityprovider.SignUpInput{
        ClientId: aws.String(userPoolClientID),
        Username: aws.String(signUpReq.Email),
        Password: aws.String(signUpReq.Password),
        UserAttributes: []types.AttributeType{
            {
                Name:  aws.String("email"),
                Value: aws.String(signUpReq.Email),
            },
        },
    }

    _, err := client.SignUp(context.TODO(), input)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 500,
            Body:       `{"error": "` + err.Error() + `"}`,
        }, nil
    }

    return events.APIGatewayProxyResponse{
        StatusCode: 200,
        Body:       `{"message": "User registered successfully. Please check your email for verification."}`,
    }, nil
}

func Login(client *cognitoidentityprovider.Client, req events.APIGatewayProxyRequest, userPoolID string, userPoolClientID string) (events.APIGatewayProxyResponse, error) {
    var loginReq LoginRequest
    if err := json.Unmarshal([]byte(req.Body), &loginReq); err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 400,
            Body:       `{"error": "Invalid request body"}`,
        }, nil
    }

    input := &cognitoidentityprovider.AdminInitiateAuthInput{
        AuthFlow: types.AuthFlowTypeAdminUserPasswordAuth,
        ClientId: aws.String(userPoolClientID),
        UserPoolId: aws.String(userPoolID),
        AuthParameters: map[string]string{
            "USERNAME": loginReq.Email,
            "PASSWORD": loginReq.Password,
        },
    }

    result, err := client.AdminInitiateAuth(context.TODO(), input)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 401,
            Body:       `{"error": "Invalid credentials"}`,
        }, nil
    }

    response := map[string]interface{}{
        "token":         *result.AuthenticationResult.AccessToken,
        "access_token":  *result.AuthenticationResult.AccessToken,
        "id_token":      *result.AuthenticationResult.IdToken,
        "refresh_token": *result.AuthenticationResult.RefreshToken,
        "message":       "Login successful",
    }

    responseBody, _ := json.Marshal(response)
    return events.APIGatewayProxyResponse{
        StatusCode: 200,
        Body:       string(responseBody),
    }, nil
}