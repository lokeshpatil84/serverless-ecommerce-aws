@echo off
echo Uploading sample product data to DynamoDB...

REM Upload each product from sample-data.json
aws dynamodb put-item --region ap-south-1 --table-name Products --item "{\"id\":{\"S\":\"1\"},\"name\":{\"S\":\"Wireless Headphones\"},\"description\":{\"S\":\"High-quality wireless headphones with noise cancellation\"},\"price\":{\"N\":\"99.99\"},\"image\":{\"S\":\"https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=300&h=200&fit=crop\"},\"category\":{\"S\":\"Electronics\"},\"stock\":{\"N\":\"50\"}}"

aws dynamodb put-item --region ap-south-1 --table-name Products --item "{\"id\":{\"S\":\"2\"},\"name\":{\"S\":\"Smart Watch\"},\"description\":{\"S\":\"Fitness tracking smartwatch with heart rate monitor\"},\"price\":{\"N\":\"199.99\"},\"image\":{\"S\":\"https://images.unsplash.com/photo-1523275335684-37898b6baf30?w=300&h=200&fit=crop\"},\"category\":{\"S\":\"Electronics\"},\"stock\":{\"N\":\"30\"}}"

aws dynamodb put-item --region ap-south-1 --table-name Products --item "{\"id\":{\"S\":\"3\"},\"name\":{\"S\":\"Coffee Mug\"},\"description\":{\"S\":\"Premium ceramic coffee mug with ergonomic handle\"},\"price\":{\"N\":\"15.99\"},\"image\":{\"S\":\"https://images.unsplash.com/photo-1514228742587-6b1558fcf93a?w=300&h=200&fit=crop\"},\"category\":{\"S\":\"Home\"},\"stock\":{\"N\":\"100\"}}"

aws dynamodb put-item --region ap-south-1 --table-name Products --item "{\"id\":{\"S\":\"4\"},\"name\":{\"S\":\"Laptop Backpack\"},\"description\":{\"S\":\"Durable laptop backpack with multiple compartments\"},\"price\":{\"N\":\"49.99\"},\"image\":{\"S\":\"https://images.unsplash.com/photo-1553062407-98eeb64c6a62?w=300&h=200&fit=crop\"},\"category\":{\"S\":\"Accessories\"},\"stock\":{\"N\":\"25\"}}"

aws dynamodb put-item --region ap-south-1 --table-name Products --item "{\"id\":{\"S\":\"5\"},\"name\":{\"S\":\"Bluetooth Speaker\"},\"description\":{\"S\":\"Portable Bluetooth speaker with excellent sound quality\"},\"price\":{\"N\":\"79.99\"},\"image\":{\"S\":\"https://images.unsplash.com/photo-1608043152269-423dbba4e7e1?w=300&h=200&fit=crop\"},\"category\":{\"S\":\"Electronics\"},\"stock\":{\"N\":\"40\"}}"

echo Sample data uploaded successfully!
pause