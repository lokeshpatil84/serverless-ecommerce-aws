@echo off
echo Deploying serverless e-commerce project...

REM Set Stripe secret key (replace with your actual key)
set STRIPE_SECRET_KEY=sk_test_dummy

REM Build the project
call scripts\build.sh

REM Deploy with Terraform
cd terraform
terraform init
terraform plan -var="stripe_secret_key=%STRIPE_SECRET_KEY%"
terraform apply -auto-approve -var="stripe_secret_key=%STRIPE_SECRET_KEY%"

REM Get API Gateway URL
for /f "tokens=*" %%i in ('terraform output -raw api_url') do set API_URL=%%i
echo API Gateway URL: %API_URL%

REM Update frontend
cd ..\frontend
powershell -Command "(Get-Content app.js) -replace 'const API_BASE_URL = ''YOUR_API_GATEWAY_URL'';', 'const API_BASE_URL = ''%API_URL%'';' | Set-Content app.js"

echo Deployment completed!
echo API URL: %API_URL%
echo Open frontend\index.html in your browser to test the application
pause