# Serverless E-commerce API

A complete serverless e-commerce backend built with Go, AWS Lambda, DynamoDB, and Stripe payments.

## Features

- User authentication with AWS Cognito
- Product catalog management
- Order processing
- Stripe payment integration
- Image processing with S3 and Lambda
- CloudFront CDN for image delivery

## Architecture

- **API Gateway**: HTTP API for REST endpoints
- **Lambda Functions**: Go-based serverless functions
- **DynamoDB**: NoSQL database for products and orders
- **S3**: Object storage for product images
- **CloudFront**: CDN for fast image delivery
- **Cognito**: User authentication and authorization

## Prerequisites

- Go 1.21+
- AWS CLI configured
- Terraform installed
- Stripe account

## Setup

1. Set environment variables in `.env` file
2. Build the project: `./scripts/build.sh`
3. Deploy to AWS: `./scripts/deploy.sh`

## API Endpoints

### Authentication
- `POST /auth/signup` - User registration
- `POST /auth/login` - User login

### Products
- `GET /products` - List all products
- `GET /products/{id}` - Get product by ID
- `PUT /products/{id}` - Update product
- `DELETE /products/{id}` - Delete product

### Orders
- `GET /orders` - List all orders
- `GET /orders/{id}` - Get order by ID
- `POST /orders` - Create new order

### Payments
- `POST /payment/intent` - Create payment intent
- `POST /payment/webhook` - Stripe webhook handler

## Environment Variables

```
AWS_REGION=ap-south-1
COGNITO_USER_POOL_ID=your-user-pool-id
STRIPE_SECRET_KEY=your-stripe-secret-key
```

## Deployment

1. Build binaries:
```bash
chmod +x scripts/build.sh
./scripts/build.sh
```

2. Deploy to AWS:
```bash
export STRIPE_SECRET_KEY=your_stripe_secret_key
chmod +x scripts/deploy.sh
./scripts/deploy.sh
```

## Project Structure

```
├── cmd/
│   ├── api/                 # Main API Lambda function
│   └── image-processor/     # Image processing Lambda
├── frontend/               # Frontend HTML/JS files
│   ├── index.html          # Main HTML file
│   └── app.js              # Frontend JavaScript
├── scripts/
│   ├── build.sh            # Build script
│   ├── deploy.sh           # Deployment script
│   └── upload-sample-data.sh # Sample data upload
├── terraform/              # Infrastructure as Code
│   ├── main.tf             # Main Terraform configuration
│   └── variables.tf        # Terraform variables
├── bin/                    # Compiled binaries (generated)
├── .env                    # Environment variables
├── .env.example            # Environment variables template
├── go.mod                  # Go module file
├── sample-data.json        # Sample product data
└── README.md
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request