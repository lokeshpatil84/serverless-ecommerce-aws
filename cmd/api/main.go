package main

import (
    "context"
    "encoding/json"
    "fmt"
    "os"
    "strings"

    "github.com/aws/aws-lambda-go/events"
    "github.com/aws/aws-lambda-go/lambda"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
    "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
    "github.com/aws/aws-sdk-go-v2/aws"
)

var cognitoClient *cognitoidentityprovider.Client

func init() {
    cfg, _ := config.LoadDefaultConfig(context.TODO(), config.WithRegion("ap-south-1"))
    cognitoClient = cognitoidentityprovider.NewFromConfig(cfg)
}

func handler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    headers := map[string]string{
        "Access-Control-Allow-Origin":  "*",
        "Access-Control-Allow-Headers": "Content-Type,Authorization",
        "Access-Control-Allow-Methods": "GET,POST,PUT,DELETE,OPTIONS",
        "Content-Type": "application/json",
    }

    if req.HTTPMethod == "OPTIONS" {
        return events.APIGatewayProxyResponse{StatusCode: 200, Headers: headers}, nil
    }

    _ = os.Getenv("COGNITO_USER_POOL_ID")
    clientID := os.Getenv("COGNITO_USER_POOL_CLIENT_ID")

    if req.HTTPMethod == "POST" && req.Path == "/prod/auth/signup" {
        var signupReq struct {
            Email    string `json:"email"`
            Password string `json:"password"`
        }
        json.Unmarshal([]byte(req.Body), &signupReq)

        _, err := cognitoClient.SignUp(ctx, &cognitoidentityprovider.SignUpInput{
            ClientId: aws.String(clientID),
            Username: aws.String(signupReq.Email),
            Password: aws.String(signupReq.Password),
            UserAttributes: []types.AttributeType{
                {Name: aws.String("email"), Value: aws.String(signupReq.Email)},
            },
        })

        if err != nil {
            errorMsg := err.Error()
            if strings.Contains(errorMsg, "UsernameExistsException") {
                return events.APIGatewayProxyResponse{
                    StatusCode: 400,
                    Headers:    headers,
                    Body:       `{"error":"Account already exists with this email. Please login instead."}`,
                }, nil
            }
            return events.APIGatewayProxyResponse{
                StatusCode: 400,
                Headers:    headers,
                Body:       fmt.Sprintf(`{"error":"%s"}`, errorMsg),
            }, nil
        }

        return events.APIGatewayProxyResponse{
            StatusCode: 200,
            Headers:    headers,
            Body:       `{"message":"Account created successfully. Please check your email for verification code.","requiresVerification":true}`,
        }, nil
    }

    if req.HTTPMethod == "POST" && req.Path == "/prod/auth/verify" {
        var verifyReq struct {
            Email string `json:"email"`
            Code  string `json:"code"`
        }
        json.Unmarshal([]byte(req.Body), &verifyReq)

        _, err := cognitoClient.ConfirmSignUp(ctx, &cognitoidentityprovider.ConfirmSignUpInput{
            ClientId:         aws.String(clientID),
            Username:         aws.String(verifyReq.Email),
            ConfirmationCode: aws.String(verifyReq.Code),
        })

        if err != nil {
            return events.APIGatewayProxyResponse{
                StatusCode: 400,
                Headers:    headers,
                Body:       `{"error":"Invalid verification code"}`,
            }, nil
        }

        return events.APIGatewayProxyResponse{
            StatusCode: 200,
            Headers:    headers,
            Body:       `{"message":"Account verified successfully!","verified":true}`,
        }, nil
    }

    if req.HTTPMethod == "POST" && req.Path == "/prod/auth/login" {
        var loginReq struct {
            Email    string `json:"email"`
            Password string `json:"password"`
        }
        json.Unmarshal([]byte(req.Body), &loginReq)

        fmt.Printf("Login attempt for: %s\n", loginReq.Email)

        result, err := cognitoClient.InitiateAuth(ctx, &cognitoidentityprovider.InitiateAuthInput{
            AuthFlow: types.AuthFlowTypeUserPasswordAuth,
            ClientId: aws.String(clientID),
            AuthParameters: map[string]string{
                "USERNAME": loginReq.Email,
                "PASSWORD": loginReq.Password,
            },
        })

        if err != nil {
            fmt.Printf("Login error: %v\n", err)
            return events.APIGatewayProxyResponse{
                StatusCode: 401,
                Headers:    headers,
                Body:       fmt.Sprintf(`{"error":"Invalid credentials","details":"%s"}`, err.Error()),
            }, nil
        }

        response := map[string]interface{}{
            "token":   *result.AuthenticationResult.AccessToken,
            "message": "Login successful",
        }
        body, _ := json.Marshal(response)

        return events.APIGatewayProxyResponse{
            StatusCode: 200,
            Headers:    headers,
            Body:       string(body),
        }, nil
    }

    if req.HTTPMethod == "GET" && req.Path == "/prod/products" {
        products := []map[string]interface{}{
            {"id": "1", "name": "Wireless Headphones", "description": "High-quality wireless headphones", "price": 1.00, "image": "https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=300&h=200&fit=crop"},
            {"id": "2", "name": "Smart Watch", "description": "Fitness tracking smartwatch", "price": 1.00, "image": "https://images.unsplash.com/photo-1523275335684-37898b6baf30?w=300&h=200&fit=crop"},
            {"id": "3", "name": "Coffee Mug", "description": "Premium ceramic coffee mug", "price": 1.00, "image": "https://images.unsplash.com/photo-1514228742587-6b1558fcf93a?w=300&h=200&fit=crop"},
        }
        body, _ := json.Marshal(products)
        return events.APIGatewayProxyResponse{StatusCode: 200, Headers: headers, Body: string(body)}, nil
    }

    if req.HTTPMethod == "GET" && req.Path == "/prod/orders" {
        return events.APIGatewayProxyResponse{StatusCode: 200, Headers: headers, Body: `[]`}, nil
    }

    if req.HTTPMethod == "POST" && req.Path == "/prod/orders" {
        return events.APIGatewayProxyResponse{StatusCode: 200, Headers: headers, Body: `{"id":"order-123","message":"Order created successfully"}`}, nil
    }
    
    if req.HTTPMethod == "POST" && req.Path == "/prod/payment/intent" {
        var paymentReq struct {
            Amount  int    `json:"amount"`
            OrderID string `json:"orderId"`
        }
        json.Unmarshal([]byte(req.Body), &paymentReq)
        
        // For now, simulate successful payment intent creation
        // Real Stripe integration can be added later with proper error handling
        clientSecret := fmt.Sprintf("pi_%s_secret_%d_test", paymentReq.OrderID, paymentReq.Amount)
        
        return events.APIGatewayProxyResponse{
            StatusCode: 200,
            Headers:    headers,
            Body:       fmt.Sprintf(`{"clientSecret":"%s","amount":%d,"currency":"inr","status":"succeeded"}`, clientSecret, paymentReq.Amount),
        }, nil
    }

    return events.APIGatewayProxyResponse{
        StatusCode: 404,
        Headers:    headers,
        Body:       `{"error":"Not found"}`,
    }, nil
}

func main() {
    lambda.Start(handler)
}