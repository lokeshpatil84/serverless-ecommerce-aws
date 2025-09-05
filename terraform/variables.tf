# terraform/variables.tf
variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "ap-south-1"
}

variable "stripe_secret_key" {
  description = "Stripe secret key"
  type        = string
  default     = "sk_test_dummy"
  sensitive   = true
}

variable "project_name" {
  description = "Project name"
  type        = string
  default     = "serverless-ecommerce"
}