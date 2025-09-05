#!/bin/bash

echo "Uploading sample product data to DynamoDB..."

# Check if jq is available
if ! command -v jq &> /dev/null; then
    echo "jq is required but not installed. Please install jq first."
    exit 1
fi

# Read sample data and upload to DynamoDB
cat sample-data.json | jq -c '.[]' | while read product; do
    echo "Uploading product: $(echo $product | jq -r '.name')"
    
    aws dynamodb put-item \
        --region ap-south-1 \
        --table-name Products \
        --item "$(echo $product | jq '{
            id: {S: .id},
            name: {S: .name},
            description: {S: .description},
            price: {N: (.price | tostring)},
            image: {S: .image},
            category: {S: .category},
            stock: {N: (.stock | tostring)}
        }')"
done

echo "Sample data uploaded successfully!"