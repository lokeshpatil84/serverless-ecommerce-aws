// pkg/orders/orders.go
package orders

import (
    "context"
    "encoding/json"
    "time"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
    "github.com/aws/aws-lambda-go/events"
    "github.com/google/uuid"
)

type Order struct {
    ID           string      `json:"id" dynamodbav:"id"`
    UserID       string      `json:"user_id" dynamodbav:"user_id"`
    Items        []OrderItem `json:"items" dynamodbav:"items"`
    Total        float64     `json:"total" dynamodbav:"total"`
    Status       string      `json:"status" dynamodbav:"status"`
    PaymentIntent string     `json:"payment_intent" dynamodbav:"payment_intent"`
    CreatedAt    string      `json:"created_at" dynamodbav:"created_at"`
    UpdatedAt    string      `json:"updated_at" dynamodbav:"updated_at"`
}

type OrderItem struct {
    ProductID string  `json:"product_id" dynamodbav:"product_id"`
    Quantity  int     `json:"quantity" dynamodbav:"quantity"`
    Price     float64 `json:"price" dynamodbav:"price"`
}

func CreateOrder(client *dynamodb.Client, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    var order Order
    if err := json.Unmarshal([]byte(req.Body), &order); err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 400,
            Body:       `{"error": "Invalid request body"}`,
        }, nil
    }

    order.ID = uuid.New().String()
    order.Status = "pending"
    order.CreatedAt = time.Now().Format(time.RFC3339)
    order.UpdatedAt = order.CreatedAt

    // Calculate total
    for _, item := range order.Items {
        order.Total += item.Price * float64(item.Quantity)
    }

    item, err := attributevalue.MarshalMap(order)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 500,
            Body:       `{"error": "Failed to marshal order"}`,
        }, nil
    }

    input := &dynamodb.PutItemInput{
        TableName: aws.String("Orders"),
        Item:      item,
    }

    _, err = client.PutItem(context.TODO(), input)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 500,
            Body:       `{"error": "Failed to create order"}`,
        }, nil
    }

    responseBody, _ := json.Marshal(order)
    return events.APIGatewayProxyResponse{
        StatusCode: 201,
        Body:       string(responseBody),
    }, nil
}

func GetOrder(client *dynamodb.Client, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    id := req.PathParameters["id"]
    
    input := &dynamodb.GetItemInput{
        TableName: aws.String("Orders"),
        Key: map[string]types.AttributeValue{
            "id": &types.AttributeValueMemberS{Value: id},
        },
    }

    result, err := client.GetItem(context.TODO(), input)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 500,
            Body:       `{"error": "Failed to fetch order"}`,
        }, nil
    }

    if result.Item == nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 404,
            Body:       `{"error": "Order not found"}`,
        }, nil
    }

    var order Order
    err = attributevalue.UnmarshalMap(result.Item, &order)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 500,
            Body:       `{"error": "Failed to parse order"}`,
        }, nil
    }

    responseBody, _ := json.Marshal(order)
    return events.APIGatewayProxyResponse{
        StatusCode: 200,
        Body:       string(responseBody),
    }, nil
}

func GetOrders(client *dynamodb.Client, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    input := &dynamodb.ScanInput{
        TableName: aws.String("Orders"),
    }

    result, err := client.Scan(context.TODO(), input)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 500,
            Body:       `{"error": "Failed to fetch orders"}`,
        }, nil
    }

    var orders []Order
    for _, item := range result.Items {
        var order Order
        err := attributevalue.UnmarshalMap(item, &order)
        if err != nil {
            return events.APIGatewayProxyResponse{
                StatusCode: 500,
                Body:       `{"error": "Failed to parse orders"}`,
            }, nil
        }
        orders = append(orders, order)
    }

    responseBody, _ := json.Marshal(orders)
    return events.APIGatewayProxyResponse{
        StatusCode: 200,
        Body:       string(responseBody),
    }, nil
}