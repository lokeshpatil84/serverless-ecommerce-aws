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
├── pkg/
│   ├── auth/               # Authentication handlers
│   ├── catalogs/           # Product catalog handlers
│   ├── orders/             # Order management handlers
│   ├── payments/           # Payment processing handlers
│   └── utils/              # Utility functions
├── scripts/
│   ├── build.sh            # Build script
│   └── deploy.sh           # Deployment script
├── terraform/              # Infrastructure as Code
├── .env                    # Environment variables
├── go.mod                  # Go module file
└── README.md
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request