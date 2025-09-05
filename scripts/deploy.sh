#!/bin/bash
set -e

echo "Deploying serverless e-commerce API..."

# Check if binaries exist
if [ ! -f "bin/api" ] || [ ! -f "bin/image-processor" ]; then
    echo "Binaries not found. Please run build.sh first."
    exit 1
fi

# Zip the binaries
echo "Creating deployment packages..."
cd bin
zip -j ../terraform/api.zip api
zip -j ../terraform/image-processor.zip image-processor
cd ..

# Initialize Terraform
echo "Initializing Terraform..."
cd terraform
terraform init

# Validate Terraform configuration
terraform validate

# Apply Terraform configuration
echo "Applying Terraform configuration..."
terraform apply -var="stripe_secret_key=${STRIPE_SECRET_KEY:-sk_test_dummy}" -auto-approve

# Get API Gateway URL
API_URL=$(terraform output -raw api_url)
echo "API Gateway URL: $API_URL"

# Update frontend with API URL
cd ../frontend
sed -i "s|const API_BASE_URL = 'YOUR_API_GATEWAY_URL';|const API_BASE_URL = '$API_URL';|g" app.js

echo "Deployment complete!"
echo "API URL: $API_URL"
echo "Frontend updated with API URL"