#!/bin/bash

# Terraform Validation Script
# Цей скрипт перевіряє Terraform конфігурацію локально

set -e

echo "🔍 Terraform Validation Script"
echo "================================"

# Перевірка чи встановлений Terraform
if ! command -v terraform &> /dev/null; then
    echo "❌ Terraform не встановлений. Встановіть Terraform спочатку."
    exit 1
fi

echo "✅ Terraform встановлений: $(terraform version | head -n1)"

# Перевірка чи встановлений gcloud
if ! command -v gcloud &> /dev/null; then
    echo "❌ Google Cloud SDK не встановлений. Встановіть gcloud спочатку."
    exit 1
fi

echo "✅ Google Cloud SDK встановлений: $(gcloud version --format='value(version)' | head -n1)"

# Перевірка аутентифікації
echo ""
echo "🔐 Перевірка аутентифікації..."
if ! gcloud auth list --filter=status:ACTIVE --format="value(account)" | grep -q .; then
    echo "❌ Не авторизований в Google Cloud. Виконайте: gcloud auth login"
    exit 1
fi

echo "✅ Авторизований як: $(gcloud auth list --filter=status:ACTIVE --format='value(account)' | head -n1)"

# Перевірка проекту
PROJECT_ID=$(grep 'project_id' terraform.tfvars | cut -d'=' -f2 | tr -d ' "')
echo "✅ Проект: $PROJECT_ID"

# Перевірка доступу до проекту
if ! gcloud projects describe "$PROJECT_ID" &> /dev/null; then
    echo "❌ Немає доступу до проекту $PROJECT_ID"
    exit 1
fi

echo "✅ Доступ до проекту підтверджено"

# Ініціалізація Terraform
echo ""
echo "🚀 Ініціалізація Terraform..."
terraform init

# Валідація синтаксису
echo ""
echo "📝 Валідація синтаксису..."
terraform validate

# Форматування коду
echo ""
echo "🎨 Форматування коду..."
terraform fmt -check

# Перевірка плану
echo ""
echo "📋 Генерація плану розгортання..."
terraform plan -out=tfplan

echo ""
echo "✅ Валідація завершена успішно!"
echo ""
echo "📊 План розгортання збережено в tfplan"
echo "Для застосування виконайте: terraform apply tfplan"
echo ""
echo "⚠️  УВАГА: Це розгорне ресурси в Google Cloud Platform"
echo "   Вартість: приблизно $50-100/місяць для production"
echo ""
echo "🔧 Для тестування в staging середовищі:"
echo "   1. Скопіюйте папку prod в staging"
echo "   2. Змініть project_id в terraform.tfvars"
echo "   3. Виконайте цей скрипт знову" 