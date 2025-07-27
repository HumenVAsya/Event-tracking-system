# Event Tracking System - Production Infrastructure

This directory contains the Terraform configuration for deploying production infrastructure for the event tracking system on Google Cloud Platform.

## 🏗️ Architecture

The system consists of the following components:

- **Cloud Run** - Main API service
- **Pub/Sub** - Event processing and queue system
- **Firestore** - NoSQL database for event storage
- **Cloud SQL (PostgreSQL)** - Relational database
- **Redis** - Cache and sessions
- **IAM** - Access control management

## 🚀 Quick Start

### Prerequisites

1. **Google Cloud SDK** installed and configured
2. **Terraform** version >= 1.0
3. **Access to GCP project** with necessary permissions

### Setup

1. **Authenticate with GCP:**

   ```bash
   gcloud auth application-default login
   gcloud config set project sandbox-gopher-inc
   ```

2. **Initialize Terraform:**

   ```bash
   terraform init
   ```

3. **Review deployment plan:**

   ```bash
   terraform plan
   ```

4. **Apply configuration:**
   ```bash
   terraform apply
   ```

## 📁 Project Structure

```
terraform/
├── modules/
│   ├── cloud_run/     # Cloud Run service
│   ├── pubsub/        # Pub/Sub topics and subscriptions
│   ├── firestore/     # Firestore database
│   ├── sql/           # Cloud SQL (PostgreSQL)
│   ├── redis/         # Redis cache
│   └── iam/           # IAM permissions
└── prod/
    ├── main.tf        # Main configuration
    ├── variables.tf   # Variables
    ├── outputs.tf     # Output values
    ├── providers.tf   # Providers
    ├── backend.tf     # Backend configuration
    └── terraform.tfvars # Variable values
```

## ⚙️ Variables

### Required variables:

- `project_id` - GCP Project ID
- `cloudrun_service_account` - Service account for Cloud Run
- `cloudrun_image` - Docker image for deployment

### Variables with default values:

- `region` - region (default: `us-west1`)
- `cloudrun_name` - Cloud Run service name
- `cloudrun_cpu` - CPU limits
- `cloudrun_memory` - Memory limits
- `pubsub_topic_name` - Pub/Sub topic name
- `firestore_location_id` - Firestore location
- `sql_instance_name` - SQL instance name
- `redis_name` - Redis instance name

## 📤 Outputs

After successful deployment, you will get:

- `cloud_run_url` - URL of deployed Cloud Run service
- `pubsub_topic_id` - ID of created Pub/Sub topic
- `pubsub_subscription_id` - Subscription ID
- `firestore_database_name` - Firestore database name
- `sql_instance_connection_name` - SQL connection name
- `sql_instance_ip` - SQL instance IP address
- `redis_host` - Redis host
- `redis_port` - Redis port

## 🔧 Configuration

### Modifying configuration

1. **Edit variables:**

   ```bash
   # Edit terraform.tfvars
   nano terraform.tfvars
   ```

2. **Review changes:**

   ```bash
   terraform plan
   ```

3. **Apply changes:**
   ```bash
   terraform apply
   ```

### Scaling

To change resources (CPU, memory, etc.), edit the corresponding variables in `terraform.tfvars`:

```hcl
cloudrun_cpu    = 1000000000  # 1 vCPU
cloudrun_memory = 512000000    # 512 MB
```

## 🛡️ Security

- All resources are created with minimal required permissions
- IAM roles are configured for secure access
- Service accounts are used for authentication

## 🧹 Cleanup

To remove all resources:

```bash
terraform destroy
```

**⚠️ Warning:** This will permanently delete all created resources!

## 📝 State Management

Terraform state is stored in Google Cloud Storage:

- Bucket: `sandbox-gopher-terraform-state`
- Prefix: `state`

## 🤝 Troubleshooting

If you encounter issues:

1. Check logs: `terraform plan -detailed-exitcode`
2. Validate configuration: `terraform validate`
3. Check formatting: `terraform fmt`

## 📚 Additional Resources

- [Terraform Google Provider](https://registry.terraform.io/providers/hashicorp/google/latest/docs)
- [Cloud Run Documentation](https://cloud.google.com/run/docs)
- [Pub/Sub Documentation](https://cloud.google.com/pubsub/docs)
- [Firestore Documentation](https://cloud.google.com/firestore/docs)
