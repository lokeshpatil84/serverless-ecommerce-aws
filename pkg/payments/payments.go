// pkg/payments/payments.go
package payments

import (
    "context"
    "encoding/json"
    "time"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
    "github.com/aws/aws-lambda-go/events"
    "github.com/stripe/stripe-go/v72"
    "github.com/stripe/stripe-go/v72/paymentintent"
)

type PaymentIntentRequest struct {
    OrderID   string  `json:"order_id"`
    Amount    float64 `json:"amount"`
    Currency  string  `json:"currency"`
}

func CreatePaymentIntent(req events.APIGatewayProxyRequest, secretKey string) (events.APIGatewayProxyResponse, error) {
    stripe.Key = secretKey

    var paymentReq PaymentIntentRequest
    if err := json.Unmarshal([]byte(req.Body), &paymentReq); err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 400,
            Body:       `{"error": "Invalid request body"}`,
        }, nil
    }

    params := &stripe.PaymentIntentParams{
        Amount:   stripe.Int64(int64(paymentReq.Amount * 100)),
        Currency: stripe.String(paymentReq.Currency),
    }
    params.AddMetadata("order_id", paymentReq.OrderID)

    pi, err := paymentintent.New(params)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 500,
            Body:       `{"error": "` + err.Error() + `"}`,
        }, nil
    }

    response := map[string]string{
        "client_secret": pi.ClientSecret,
        "payment_intent_id": pi.ID,
    }

    responseBody, err := json.Marshal(response)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 500,
            Body:       `{"error": "Failed to marshal response"}`,
        }, nil
    }
    return events.APIGatewayProxyResponse{
        StatusCode: 200,
        Body:       string(responseBody),
    }, nil
}

func HandleWebhook(req events.APIGatewayProxyRequest, secretKey string, dbClient *dynamodb.Client) (events.APIGatewayProxyResponse, error) {
    stripe.Key = secretKey

    event := stripe.Event{}
    if err := json.Unmarshal([]byte(req.Body), &event); err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 400,
            Body:       `{"error": "Invalid webhook payload"}`,
        }, nil
    }

    switch event.Type {
    case "payment_intent.succeeded":
        var paymentIntent stripe.PaymentIntent
        err := json.Unmarshal(event.Data.Raw, &paymentIntent)
        if err != nil {
            return events.APIGatewayProxyResponse{
                StatusCode: 400,
                Body:       `{"error": "Error parsing payment intent"}`,
            }, nil
        }

        // Update order status in DynamoDB
        orderID := paymentIntent.Metadata["order_id"]
        input := &dynamodb.UpdateItemInput{
            TableName: aws.String("Orders"),
            Key: map[string]types.AttributeValue{
                "id": &types.AttributeValueMemberS{Value: orderID},
            },
            UpdateExpression: aws.String("set #status = :s, #payment_intent = :p, #updated_at = :u"),
            ExpressionAttributeNames: map[string]string{
                "#status": "status",
                "#payment_intent": "payment_intent",
                "#updated_at": "updated_at",
            },
            ExpressionAttributeValues: map[string]types.AttributeValue{
                ":s": &types.AttributeValueMemberS{Value: "paid"},
                ":p": &types.AttributeValueMemberS{Value: paymentIntent.ID},
                ":u": &types.AttributeValueMemberS{Value: time.Now().Format(time.RFC3339)},
            },
        }

        _, err = dbClient.UpdateItem(context.TODO(), input)
        if err != nil {
            return events.APIGatewayProxyResponse{
                StatusCode: 500,
                Body:       `{"error": "Failed to update order status"}`,
            }, nil
        }
    }

    return events.APIGatewayProxyResponse{
        StatusCode: 200,
        Body:       `{"status": "success"}`,
    }, nil
}