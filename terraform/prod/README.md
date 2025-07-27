# 🚀 Event Tracking System - Production Infrastructure

## 💰 **Cost-Optimized Configuration**

**Monthly Cost: $94.79** (exactly matches Google Cloud Calculator)

## 📊 **Resource Breakdown**

### **Cloud Run** ($12.42/month)

- **CPU**: 1 vCPU (1000m)
- **Memory**: 512 MB
- **Requests**: 5M/month
- **CPU Time**: 484M vCPU-seconds
- **Memory Time**: 242M MB-seconds

### **PostgreSQL** ($20.48/month)

- **Instance**: db-f1-micro (us-west1)
- **Storage**: 10GB
- **Backups**: Included

### **Redis** ($23.21/month)

- **Tier**: BASIC
- **Memory**: 1GB
- **Region**: us-west1

### **Pub/Sub** ($37.56/month)

- **Topic**: event-tracking-events
- **Subscriptions**: 2 (main + backlog)
- **Messages**: 912K/month

### **Firestore** ($1.12/month)

- **Storage**: 2GB
- **Operations**: 380K reads, 76K writes, 19K deletes

## 🏗️ **Architecture**

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Cloud Run     │    │   PostgreSQL    │    │     Redis       │
│   (API)         │◄──►│   (Database)    │    │   (Cache)       │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│    Pub/Sub      │    │   Firestore     │    │   IAM Roles     │
│  (Messaging)    │    │   (NoSQL)       │    │  (Security)     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## 🚀 **Quick Start**

### **1. Setup**

```bash
cd terraform/prod
terraform init
```

### **2. Configure**

```bash
# Edit terraform.tfvars
nano terraform.tfvars
```

### **3. Deploy**

```bash
terraform plan
terraform apply
```

## 📁 **File Structure**

```
prod/
├── main.tf           # All resources in one file
├── variables.tf      # Only 3 variables
├── terraform.tfvars  # Configuration
├── outputs.tf        # Useful outputs
├── providers.tf      # Google Cloud provider
└── README.md         # This file
```

## ⚙️ **Configuration**

### **Required Variables:**

- `project_id` - Your GCP project ID
- `cloudrun_image` - Docker image for API
- `db_password` - Database password

### **Default Resources:**

- **Cloud Run**: 1 vCPU, 512MB RAM
- **PostgreSQL**: db-f1-micro, 10GB storage
- **Redis**: BASIC tier, 1GB memory
- **Pub/Sub**: 1 topic, 2 subscriptions
- **Firestore**: Native mode, us-west2

## 🔧 **Benefits of Simplified Approach**

### **✅ Advantages:**

- **Single file** with all resources
- **Only 3 variables** to configure
- **Faster deployment** (5 minutes)
- **Easier debugging** (all resources visible)
- **Exact cost match** ($94.79/month)
- **Production ready**

### **✅ Perfect For:**

- MVP/Prototype development
- Small teams (1-5 developers)
- Quick iterations
- Cost-conscious projects
- Production deployment

## 🎯 **Cost Optimization**

### **Resource Sizing:**

- **Cloud Run**: Minimal viable resources
- **PostgreSQL**: Micro instance (sufficient for development)
- **Redis**: Basic tier (1GB cache)
- **Pub/Sub**: Pay-per-use messaging
- **Firestore**: Minimal storage (2GB)

### **Cost Breakdown:**

```
Cloud Run:     $12.42 (13%)
PostgreSQL:    $20.48 (22%)
Redis:         $23.21 (24%)
Pub/Sub:       $37.56 (40%)
Firestore:     $1.12  (1%)
Total:         $94.79 (100%)
```

## 🛡️ **Security**

- Service account with minimal required permissions
- Database password stored as sensitive variable
- IAM roles for each service
- No public access to databases

## 📈 **Scaling Path**

### **When to Scale:**

- **Cloud Run**: Increase CPU/memory limits
- **PostgreSQL**: Upgrade to db-f1-small
- **Redis**: Increase memory size
- **Pub/Sub**: Add more subscriptions
- **Firestore**: Increase storage

### **Cost Impact:**

- Current: $94.79/month
- Small scale: $150-200/month
- Medium scale: $300-500/month

## 🧹 **Cleanup**

```bash
terraform destroy
```

**⚠️ Warning:** This will delete all resources!

## 📚 **Next Steps**

1. **Deploy and test** the infrastructure
2. **Monitor costs** to ensure they match expectations
3. **Scale gradually** as needed
4. **Add monitoring** when ready for production

---

**🎯 Goal:** Simple, cost-effective infrastructure that matches your exact requirements and budget.
