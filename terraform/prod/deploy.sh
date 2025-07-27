#!/bin/bash

# Event Tracking System - Production Deployment Script
# Cost: $94.79/month

set -e

echo "🚀 Event Tracking System - Production Deployment"
echo "================================================"
echo "💰 Monthly Cost: $94.79"
echo ""

# Check if terraform is installed
if ! command -v terraform &> /dev/null; then
    echo "❌ Terraform is not installed. Please install Terraform first."
    exit 1
fi

echo "✅ Terraform installed: $(terraform version | head -n1)"

# Check if gcloud is installed
if ! command -v gcloud &> /dev/null; then
    echo "❌ Google Cloud SDK is not installed. Please install gcloud first."
    exit 1
fi

echo "✅ Google Cloud SDK installed: $(gcloud version --format='value(version)' | head -n1)"

# Check authentication
echo ""
echo "🔐 Checking authentication..."
if ! gcloud auth list --filter=status:ACTIVE --format="value(account)" | grep -q .; then
    echo "❌ Not authenticated to Google Cloud. Please run: gcloud auth login"
    exit 1
fi

echo "✅ Authenticated as: $(gcloud auth list --filter=status:ACTIVE --format='value(account)' | head -n1)"

# Check project
PROJECT_ID=$(grep 'project_id' terraform.tfvars | cut -d'=' -f2 | tr -d ' "')
echo "✅ Project: $PROJECT_ID"

# Check project access
if ! gcloud projects describe "$PROJECT_ID" &> /dev/null; then
    echo "❌ No access to project $PROJECT_ID"
    exit 1
fi

echo "✅ Project access confirmed"

# Check if terraform.tfvars is configured
if grep -q "your-secure-production-password-here" terraform.tfvars; then
    echo ""
    echo "⚠️  WARNING: Please update terraform.tfvars with your actual values:"
    echo "   - Set a secure database password"
    echo "   - Verify project_id is correct"
    echo "   - Verify cloudrun_image is correct"
    echo ""
    echo "Edit terraform.tfvars and run this script again."
    exit 1
fi

echo "✅ Configuration looks good"

# Initialize Terraform
echo ""
echo "🚀 Initializing Terraform..."
terraform init

# Validate configuration
echo ""
echo "📝 Validating configuration..."
terraform validate

# Show plan
echo ""
echo "📋 Deployment plan:"
terraform plan

echo ""
echo "⚠️  WARNING: This will deploy resources costing ~$94.79/month"
echo "   - Cloud Run: $12.42/month"
echo "   - PostgreSQL: $20.48/month"
echo "   - Redis: $23.21/month"
echo "   - Pub/Sub: $37.56/month"
echo "   - Firestore: $1.12/month"
echo ""

read -p "Do you want to proceed with deployment? (y/N): " -n 1 -r
echo

if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo ""
    echo "🚀 Deploying infrastructure..."
    terraform apply -auto-approve
    
    echo ""
    echo "✅ Deployment completed successfully!"
    echo ""
    echo "📊 Outputs:"
    terraform output
    
    echo ""
    echo "🔗 Next steps:"
    echo "   1. Test your API endpoints"
    echo "   2. Monitor costs in Google Cloud Console"
    echo "   3. Set up monitoring and alerting"
    echo ""
    echo "🧹 To destroy resources: terraform destroy"
else
    echo "❌ Deployment cancelled"
    exit 1
fi 