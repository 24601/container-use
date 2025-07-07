#!/bin/bash

# MCP Server Rollback Script
# This script handles rollback operations for deployments

set -euo pipefail

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"

ENVIRONMENT="${1:-staging}"
REVISION="${2:-}"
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

# Function to validate environment
validate_environment() {
    case "${ENVIRONMENT}" in
        staging|production)
            log "Valid environment: ${ENVIRONMENT}"
            ;;
        *)
            error "Invalid environment: ${ENVIRONMENT}. Must be 'staging' or 'production'"
            exit 1
            ;;
    esac
}

# Function to check cluster connectivity
check_cluster_connectivity() {
    log "Checking Kubernetes cluster connectivity..."
    
    if ! kubectl cluster-info &> /dev/null; then
        error "Cannot connect to Kubernetes cluster"
        exit 1
    fi
    
    success "Cluster connectivity check passed"
}

# Function to show deployment history
show_deployment_history() {
    local namespace="mcp-${ENVIRONMENT}"
    local deployment_name="mcp-server-${ENVIRONMENT}"
    
    log "Deployment history for ${deployment_name}:"
    kubectl rollout history deployment/"${deployment_name}" -n "${namespace}"
}

# Function to show current deployment status
show_current_status() {
    local namespace="mcp-${ENVIRONMENT}"
    local deployment_name="mcp-server-${ENVIRONMENT}"
    
    log "Current deployment status:"
    kubectl get deployment "${deployment_name}" -n "${namespace}" -o wide
    
    log "Current pods:"
    kubectl get pods -n "${namespace}" -l app=mcp-server,environment="${ENVIRONMENT}"
}

# Function to perform rollback
perform_rollback() {
    local namespace="mcp-${ENVIRONMENT}"
    local deployment_name="mcp-server-${ENVIRONMENT}"
    
    if [[ "${DRY_RUN}" == "true" ]]; then
        if [[ -n "${REVISION}" ]]; then
            log "DRY RUN: Would rollback ${deployment_name} to revision ${REVISION}"
        else
            log "DRY RUN: Would rollback ${deployment_name} to previous revision"
        fi
        return 0
    fi
    
    log "Performing rollback..."
    
    if [[ -n "${REVISION}" ]]; then
        log "Rolling back to revision ${REVISION}..."
        kubectl rollout undo deployment/"${deployment_name}" -n "${namespace}" --to-revision="${REVISION}"
    else
        log "Rolling back to previous revision..."
        kubectl rollout undo deployment/"${deployment_name}" -n "${namespace}"
    fi
    
    log "Waiting for rollback to complete..."
    kubectl rollout status deployment/"${deployment_name}" -n "${namespace}" --timeout=300s
    
    success "Rollback completed successfully"
}

# Function to verify rollback
verify_rollback() {
    if [[ "${DRY_RUN}" == "true" ]]; then
        log "DRY RUN: Skipping rollback verification"
        return 0
    fi
    
    local namespace="mcp-${ENVIRONMENT}"
    local deployment_name="mcp-server-${ENVIRONMENT}"
    
    log "Verifying rollback..."
    
    # Check deployment status
    local ready_replicas
    ready_replicas=$(kubectl get deployment "${deployment_name}" -n "${namespace}" -o jsonpath='{.status.readyReplicas}')
    local desired_replicas
    desired_replicas=$(kubectl get deployment "${deployment_name}" -n "${namespace}" -o jsonpath='{.spec.replicas}')
    
    if [[ "${ready_replicas:-0}" -eq "${desired_replicas:-0}" ]] && [[ "${desired_replicas:-0}" -gt 0 ]]; then
        success "Rollback verification passed - all replicas are ready"
    else
        error "Rollback verification failed - not all replicas are ready"
        exit 1
    fi
    
    # Run health checks
    log "Running health checks..."
    local service_name="mcp-server-service-${ENVIRONMENT}"
    
    kubectl port-forward service/"${service_name}" 8080:80 -n "${namespace}" &
    local port_forward_pid=$!
    
    sleep 10
    
    if curl -f http://localhost:8080/health &> /dev/null; then
        success "Health check passed after rollback"
    else
        error "Health check failed after rollback"
        kill "${port_forward_pid}" 2>/dev/null || true
        exit 1
    fi
    
    kill "${port_forward_pid}" 2>/dev/null || true
}

# Function to send notifications
send_notifications() {
    local status="${1:-success}"
    local message
    
    if [[ "${status}" == "success" ]]; then
        message="✅ MCP Server rollback in ${ENVIRONMENT} completed successfully"
    else
        message="❌ MCP Server rollback in ${ENVIRONMENT} failed"
    fi
    
    log "Notification: ${message}"
}

# Function to show usage
show_usage() {
    cat << EOF
Usage: $0 [ENVIRONMENT] [REVISION]

Arguments:
  ENVIRONMENT   Target environment (staging|production) [default: staging]
  REVISION      Specific revision to rollback to [optional]

Environment Variables:
  DRY_RUN       Set to 'true' to perform a dry run [default: false]

Examples:
  $0 staging                    # Rollback to previous revision
  $0 production 5               # Rollback to revision 5
  DRY_RUN=true $0 staging       # Dry run rollback

Commands:
  $0 staging --history          # Show deployment history
  $0 staging --status           # Show current status

EOF
}

# Main execution
main() {
    # Check for special commands
    if [[ "${2:-}" == "--history" ]]; then
        validate_environment
        check_cluster_connectivity
        show_deployment_history
        exit 0
    elif [[ "${2:-}" == "--status" ]]; then
        validate_environment
        check_cluster_connectivity
        show_current_status
        exit 0
    fi
    
    # Check for help flag
    if [[ "${1:-}" == "-h" ]] || [[ "${1:-}" == "--help" ]]; then
        show_usage
        exit 0
    fi
    
    log "Starting MCP Server rollback..."
    log "Environment: ${ENVIRONMENT}"
    log "Revision: ${REVISION:-previous}"
    log "Dry Run: ${DRY_RUN}"
    
    # Trap to handle cleanup on exit
    trap 'send_notifications "failure"' ERR
    
    # Validate and show current state
    validate_environment
    check_cluster_connectivity
    show_current_status
    show_deployment_history
    
    # Confirm rollback (unless dry run)
    if [[ "${DRY_RUN}" != "true" ]]; then
        echo -n "Are you sure you want to rollback the deployment? (y/N): "
        read -r confirmation
        if [[ "${confirmation}" != "y" ]] && [[ "${confirmation}" != "Y" ]]; then
            log "Rollback cancelled by user"
            exit 0
        fi
    fi
    
    # Perform rollback
    perform_rollback
    verify_rollback
    
    # Show final status
    log "Final deployment status:"
    show_current_status
    
    send_notifications "success"
    success "MCP Server rollback completed successfully!"
}

# Run main function
main "$@"