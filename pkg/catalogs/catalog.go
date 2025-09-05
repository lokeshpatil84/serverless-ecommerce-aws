// pkg/catalogs/catalog.go
package catalogs

import (
    "context"
    "encoding/json"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
    "github.com/aws/aws-lambda-go/events"
    "github.com/google/uuid"
)

type Product struct {
    ID          string  `json:"id" dynamodbav:"id"`
    Name        string  `json:"name" dynamodbav:"name"`
    Description string  `json:"description" dynamodbav:"description"`
    Price       float64 `json:"price" dynamodbav:"price"`
    Stock       int     `json:"stock" dynamodbav:"stock"`
    Image       string  `json:"image" dynamodbav:"image"`
    Category    string  `json:"category" dynamodbav:"category"`
}

func GetProducts(client *dynamodb.Client, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    input := &dynamodb.ScanInput{
        TableName: aws.String("Products"),
    }

    result, err := client.Scan(context.TODO(), input)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 500,
            Body:       `{"error": "Failed to fetch products"}`,
        }, nil
    }

    var products []Product
    for _, item := range result.Items {
        var product Product
        err := attributevalue.UnmarshalMap(item, &product)
        if err != nil {
            return events.APIGatewayProxyResponse{
                StatusCode: 500,
                Body:       `{"error": "Failed to parse products"}`,
            }, nil
        }
        products = append(products, product)
    }

    responseBody, _ := json.Marshal(products)
    return events.APIGatewayProxyResponse{
        StatusCode: 200,
        Body:       string(responseBody),
    }, nil
}

func GetProduct(client *dynamodb.Client, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    id := req.PathParameters["id"]
    
    input := &dynamodb.GetItemInput{
        TableName: aws.String("Products"),
        Key: map[string]types.AttributeValue{
            "id": &types.AttributeValueMemberS{Value: id},
        },
    }

    result, err := client.GetItem(context.TODO(), input)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 500,
            Body:       `{"error": "Failed to fetch product"}`,
        }, nil
    }

    if result.Item == nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 404,
            Body:       `{"error": "Product not found"}`,
        }, nil
    }

    var product Product
    err = attributevalue.UnmarshalMap(result.Item, &product)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 500,
            Body:       `{"error": "Failed to parse product"}`,
        }, nil
    }

    responseBody, _ := json.Marshal(product)
    return events.APIGatewayProxyResponse{
        StatusCode: 200,
        Body:       string(responseBody),
    }, nil
}

func CreateProduct(client *dynamodb.Client, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    var product Product
    if err := json.Unmarshal([]byte(req.Body), &product); err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 400,
            Body:       `{"error": "Invalid request body"}`,
        }, nil
    }

    product.ID = uuid.New().String()

    item, err := attributevalue.MarshalMap(product)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 500,
            Body:       `{"error": "Failed to marshal product"}`,
        }, nil
    }

    input := &dynamodb.PutItemInput{
        TableName: aws.String("Products"),
        Item:      item,
    }

    _, err = client.PutItem(context.TODO(), input)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 500,
            Body:       `{"error": "Failed to create product"}`,
        }, nil
    }

    responseBody, _ := json.Marshal(product)
    return events.APIGatewayProxyResponse{
        StatusCode: 201,
        Body:       string(responseBody),
    }, nil
}

func UpdateProduct(client *dynamodb.Client, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    id := req.PathParameters["id"]
    
    var product Product
    if err := json.Unmarshal([]byte(req.Body), &product); err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 400,
            Body:       `{"error": "Invalid request body"}`,
        }, nil
    }

    product.ID = id

    item, err := attributevalue.MarshalMap(product)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 500,
            Body:       `{"error": "Failed to marshal product"}`,
        }, nil
    }

    input := &dynamodb.PutItemInput{
        TableName: aws.String("Products"),
        Item:      item,
    }

    _, err = client.PutItem(context.TODO(), input)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 500,
            Body:       `{"error": "Failed to update product"}`,
        }, nil
    }

    responseBody, _ := json.Marshal(product)
    return events.APIGatewayProxyResponse{
        StatusCode: 200,
        Body:       string(responseBody),
    }, nil
}

func DeleteProduct(client *dynamodb.Client, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
    id := req.PathParameters["id"]
    
    input := &dynamodb.DeleteItemInput{
        TableName: aws.String("Products"),
        Key: map[string]types.AttributeValue{
            "id": &types.AttributeValueMemberS{Value: id},
        },
    }

    _, err := client.DeleteItem(context.TODO(), input)
    if err != nil {
        return events.APIGatewayProxyResponse{
            StatusCode: 500,
            Body:       `{"error": "Failed to delete product"}`,
        }, nil
    }

    return events.APIGatewayProxyResponse{
        StatusCode: 200,
        Body:       `{"message": "Product deleted successfully"}`,
    }, nil
}