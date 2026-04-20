variable "aws_region" {
  description = "AWS region to deploy into"
  type        = string
  default     = "eu-west-1"
}

variable "app_name" {
  description = "Application name used for resource naming"
  type        = string
  default     = "pack-calculator"
}

variable "lambda_binary_path" {
  description = "Path to the compiled bootstrap binary (built with TARGET=lambda)"
  type        = string
  default     = "../bin/bootstrap"
}

variable "lambda_memory" {
  description = "Lambda memory in MB"
  type        = number
  default     = 128
}

variable "lambda_timeout" {
  description = "Lambda timeout in seconds (max 29 for API Gateway)"
  type        = number
  default     = 29
}
