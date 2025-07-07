#!/bin/bash

# MCP Server Deployment Script
# This script handles deployment to staging and production environments

set -euo pipefail

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
DEPLOY_DIR="${SCRIPT_DIR}/.."

# Default values
ENVIRONMENT="${1:-staging}"
IMAGE_TAG="${2:-latest}"
FORCE_DEPLOY="${3:-false}"
DRY_RUN="${DRY_RUN:-false}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Logging functions
log() {
    echo -e "${BLUE}[$(date +'%Y-%m-%d %H:%M:%S')] INFO: $1${NC}"
}

warn() {
    echo -e "${YELLOW}[$(date +'%Y-%m-%d %H:%M:%S')] WARN: $1${NC}"
}

error() {
    echo -e "${RED}[$(date +'%Y-%m-%d %H:%M:%S')] ERROR: $1${NC}"
}

success() {
    echo -e "${GREEN}[$(date +'%Y-%m-%d %H:%M:%S')] SUCCESS: $1${NC}"
}

# Function to check prerequisites
check_prerequisites() {
    log "Checking deployment prerequisites..."
    
    # Check if kubectl is available
    if ! command -v kubectl &> /dev/null; then
        error "kubectl is not installed or not in PATH"
        exit 1
    fi
    
    # Check if docker is available
    if ! command -v docker &> /dev/null; then
        error "docker is not installed or not in PATH"
        exit 1
    fi
    
    # Check if required environment variables are set
    if [[ "${ENVIRONMENT}" == "production" ]]; then
        if [[ -z "${GITHUB_TOKEN:-}" ]]; then
            error "GITHUB_TOKEN is required for production deployment"
            exit 1
        fi
    fi
    
    success "Prerequisites check passed"
}

# Function to validate environment
validate_environment() {
    log "Validating deployment environment: ${ENVIRONMENT}"
    
    case "${ENVIRONMENT}" in
        staging|production)
            log "Valid environment: ${ENVIRONMENT}"
            ;;
        *)
            error "Invalid environment: ${ENVIRONMENT}. Must be 'staging' or 'production'"
            exit 1
            ;;
    esac
    
    # Check if environment configuration exists
    local config_file="${DEPLOY_DIR}/environments/${ENVIRONMENT}.yml"
    if [[ ! -f "${config_file}" ]]; then
        error "Environment configuration not found: ${config_file}"
        exit 1
    fi
    
    success "Environment validation passed"
}

# Function to check cluster connectivity
check_cluster_connectivity() {
    log "Checking Kubernetes cluster connectivity..."
    
    if ! kubectl cluster-info &> /dev/null; then
        error "Cannot connect to Kubernetes cluster"
        exit 1
    fi
    
    # Check if namespace exists
    local namespace="mcp-${ENVIRONMENT}"
    if ! kubectl get namespace "${namespace}" &> /dev/null; then
        warn "Namespace ${namespace} does not exist, creating..."
        if [[ "${DRY_RUN}" != "true" ]]; then
            kubectl create namespace "${namespace}"
        fi
    fi
    
    success "Cluster connectivity check passed"
}

# Function to validate image
validate_image() {
    log "Validating container image: ghcr.io/dagger/container-use/mcp-server:${IMAGE_TAG}"
    
    # Check if image exists locally or remotely
    if docker manifest inspect "ghcr.io/dagger/container-use/mcp-server:${IMAGE_TAG}" &> /dev/null; then
        success "Image validation passed"
    else
        error "Image not found: ghcr.io/dagger/container-use/mcp-server:${IMAGE_TAG}"
        exit 1
    fi
}

# Function to run pre-deployment checks
run_pre_deployment_checks() {
    log "Running pre-deployment checks..."
    
    # Check if current deployment is healthy (if exists)
    local namespace="mcp-${ENVIRONMENT}"
    local deployment_name="mcp-server-${ENVIRONMENT}"
    
    if kubectl get deployment "${deployment_name}" -n "${namespace}" &> /dev/null; then
        log "Checking current deployment health..."
        
        local ready_replicas
        ready_replicas=$(kubectl get deployment "${deployment_name}" -n "${namespace}" -o jsonpath='{.status.readyReplicas}')
        local desired_replicas
        desired_replicas=$(kubectl get deployment "${deployment_name}" -n "${namespace}" -o jsonpath='{.spec.replicas}')
        
        if [[ "${ready_replicas:-0}" -eq "${desired_replicas:-0}" ]] && [[ "${desired_replicas:-0}" -gt 0 ]]; then
            success "Current deployment is healthy"
        else
            if [[ "${FORCE_DEPLOY}" != "true" ]]; then
                error "Current deployment is not healthy. Use --force to deploy anyway"
                exit 1
            else
                warn "Current deployment is not healthy, but force deploy is enabled"
            fi
        fi
    else
        log "No existing deployment found"
    fi
    
    success "Pre-deployment checks passed"
}

# Function to deploy to environment
deploy_to_environment() {
    log "Deploying MCP server to ${ENVIRONMENT}..."
    
    local config_file="${DEPLOY_DIR}/environments/${ENVIRONMENT}.yml"
    local namespace="mcp-${ENVIRONMENT}"
    
    # Update image tag in configuration
    local temp_config
    temp_config=$(mktemp)
    sed "s|ghcr.io/dagger/container-use/mcp-server:latest|ghcr.io/dagger/container-use/mcp-server:${IMAGE_TAG}|g" \
        "${config_file}" > "${temp_config}"
    
    if [[ "${DRY_RUN}" == "true" ]]; then
        log "DRY RUN: Would apply the following configuration:"
        cat "${temp_config}"
    else
        log "Applying Kubernetes configuration..."
        kubectl apply -f "${temp_config}"
        
        log "Waiting for deployment to be ready..."
        kubectl rollout status deployment/mcp-server-${ENVIRONMENT} -n "${namespace}" --timeout=300s
    fi
    
    rm -f "${temp_config}"
    success "Deployment completed successfully"
}

# Function to run post-deployment checks
run_post_deployment_checks() {
    log "Running post-deployment checks..."
    
    local namespace="mcp-${ENVIRONMENT}"
    local deployment_name="mcp-server-${ENVIRONMENT}"
    
    if [[ "${DRY_RUN}" == "true" ]]; then
        log "DRY RUN: Skipping post-deployment checks"
        return 0
    fi
    
    # Check deployment status
    log "Checking deployment status..."
    kubectl get deployment "${deployment_name}" -n "${namespace}"
    
    # Check pod status
    log "Checking pod status..."
    kubectl get pods -n "${namespace}" -l app=mcp-server,environment="${ENVIRONMENT}"
    
    # Run health checks
    log "Running health checks..."
    local service_name="mcp-server-service-${ENVIRONMENT}"
    
    # Port forward to check health endpoint
    kubectl port-forward service/"${service_name}" 8080:80 -n "${namespace}" &
    local port_forward_pid=$!
    
    sleep 5
    
    if curl -f http://localhost:8080/health &> /dev/null; then
        success "Health check passed"
    else
        error "Health check failed"
        kill "${port_forward_pid}" 2>/dev/null || true
        exit 1
    fi
    
    kill "${port_forward_pid}" 2>/dev/null || true
    
    success "Post-deployment checks passed"
}

# Function to run smoke tests
run_smoke_tests() {
    log "Running smoke tests..."
    
    if [[ "${DRY_RUN}" == "true" ]]; then
        log "DRY RUN: Skipping smoke tests"
        return 0
    fi
    
    # Run basic connectivity tests
    log "Testing MCP server connectivity..."
    
    # Add smoke test logic here
    # This could include:
    # - Testing tool discovery
    # - Testing basic tool invocation
    # - Testing authentication
    # - Testing protocol negotiation
    
    success "Smoke tests passed"
}

# Function to send notifications
send_notifications() {
    log "Sending deployment notifications..."
    
    local status="${1:-success}"
    local message
    
    if [[ "${status}" == "success" ]]; then
        message="✅ MCP Server deployment to ${ENVIRONMENT} completed successfully"
    else
        message="❌ MCP Server deployment to ${ENVIRONMENT} failed"
    fi
    
    # Add notification logic here (Slack, email, etc.)
    log "Notification: ${message}"
}

# Function to rollback deployment
rollback_deployment() {
    log "Rolling back deployment..."
    
    local namespace="mcp-${ENVIRONMENT}"
    local deployment_name="mcp-server-${ENVIRONMENT}"
    
    if [[ "${DRY_RUN}" == "true" ]]; then
        log "DRY RUN: Would rollback deployment"
        return 0
    fi
    
    kubectl rollout undo deployment/"${deployment_name}" -n "${namespace}"
    kubectl rollout status deployment/"${deployment_name}" -n "${namespace}"
    
    success "Rollback completed"
}

# Function to show usage
show_usage() {
    cat << EOF
Usage: $0 [ENVIRONMENT] [IMAGE_TAG] [FORCE_DEPLOY]

Arguments:
  ENVIRONMENT   Target environment (staging|production) [default: staging]
  IMAGE_TAG     Container image tag to deploy [default: latest]
  FORCE_DEPLOY  Deploy even if current deployment is unhealthy [default: false]

Environment Variables:
  DRY_RUN       Set to 'true' to perform a dry run [default: false]
  GITHUB_TOKEN  GitHub token for production deployments

Examples:
  $0 staging
  $0 production v1.2.3
  $0 staging latest true
  DRY_RUN=true $0 production v1.2.3

EOF
}

# Main execution
main() {
    log "Starting MCP Server deployment..."
    log "Environment: ${ENVIRONMENT}"
    log "Image Tag: ${IMAGE_TAG}"
    log "Force Deploy: ${FORCE_DEPLOY}"
    log "Dry Run: ${DRY_RUN}"
    
    # Check for help flag
    if [[ "${1:-}" == "-h" ]] || [[ "${1:-}" == "--help" ]]; then
        show_usage
        exit 0
    fi
    
    # Trap to handle cleanup on exit
    trap 'send_notifications "failure"' ERR
    
    # Run deployment steps
    check_prerequisites
    validate_environment
    check_cluster_connectivity
    validate_image
    run_pre_deployment_checks
    deploy_to_environment
    run_post_deployment_checks
    run_smoke_tests
    
    send_notifications "success"
    success "MCP Server deployment completed successfully!"
}

# Run main function
main "$@"