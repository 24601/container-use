import axios, { AxiosResponse } from 'axios';
import {
  Configuration,
  GlobalConfiguration,
  RepositoryConfiguration,
  ConfigRole,
  UserAssignment,
  Team,
  TestResult,
  AuditEntry,
  Permission,
  ApiResponse
} from '../types/configuration';

// Create axios instance with base configuration
const api = axios.create({
  baseURL: '/api',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add request interceptor for authentication
api.interceptors.request.use((config) => {
  // Add authentication token if available
  const token = localStorage.getItem('auth_token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Add response interceptor for enhanced error handling
api.interceptors.response.use(
  (response) => response,
  (error) => {
    // Enhanced error handling for structured API errors
    if (error.response?.data) {
      const apiError = error.response.data;
      
      // If it's a structured API error, enhance the error object
      if (apiError.type && apiError.message) {
        error.apiError = {
          type: apiError.type,
          message: apiError.message,
          details: apiError.details,
          code: apiError.code,
          requestId: apiError.requestId,
          timestamp: apiError.timestamp,
          suggestions: apiError.suggestions || [],
        };
      }
    }

    if (error.response?.status === 401) {
      // Handle authentication errors
      localStorage.removeItem('auth_token');
      window.location.href = '/login';
    }
    
    return Promise.reject(error);
  }
);

// Configuration API endpoints
export const configurationApi = {
  // Complete configuration
  getConfiguration: (): Promise<AxiosResponse<Configuration>> =>
    api.get('/configuration'),

  updateConfiguration: (config: Configuration): Promise<AxiosResponse<ApiResponse>> =>
    api.put('/configuration', config),

  // Global configuration
  getGlobalConfiguration: (): Promise<AxiosResponse<GlobalConfiguration>> =>
    api.get('/configuration/global'),

  updateGlobalConfiguration: (config: GlobalConfiguration): Promise<AxiosResponse<ApiResponse>> =>
    api.put('/configuration/global', config),

  // Repository configuration
  getRepositoryConfiguration: (repoId: string): Promise<AxiosResponse<RepositoryConfiguration>> =>
    api.get(`/configuration/repository/${repoId}`),

  updateRepositoryConfiguration: (
    repoId: string,
    config: RepositoryConfiguration
  ): Promise<AxiosResponse<ApiResponse>> =>
    api.put(`/configuration/repository/${repoId}`, config),

  deleteRepositoryConfiguration: (repoId: string): Promise<AxiosResponse<ApiResponse>> =>
    api.delete(`/configuration/repository/${repoId}`),

  // Configuration testing
  testConfiguration: (config: Configuration): Promise<AxiosResponse<TestResult>> =>
    api.post('/configuration/test', config),
};

// Role management API endpoints
export const roleApi = {
  getRoles: (): Promise<AxiosResponse<Record<string, ConfigRole>>> =>
    api.get('/roles'),

  createRole: (role: Omit<ConfigRole, 'createdAt' | 'updatedAt'>): Promise<AxiosResponse<ApiResponse>> =>
    api.post('/roles', role),

  getRole: (roleId: string): Promise<AxiosResponse<ConfigRole>> =>
    api.get(`/roles/${roleId}`),

  updateRole: (roleId: string, role: Partial<ConfigRole>): Promise<AxiosResponse<ApiResponse>> =>
    api.put(`/roles/${roleId}`, role),

  deleteRole: (roleId: string): Promise<AxiosResponse<ApiResponse>> =>
    api.delete(`/roles/${roleId}`),
};

// User management API endpoints
export const userApi = {
  getUsers: (): Promise<AxiosResponse<Record<string, UserAssignment>>> =>
    api.get('/users'),

  createUser: (user: Omit<UserAssignment, 'createdAt' | 'updatedAt'>): Promise<AxiosResponse<ApiResponse>> =>
    api.post('/users', user),

  getUser: (userId: string): Promise<AxiosResponse<UserAssignment>> =>
    api.get(`/users/${userId}`),

  updateUser: (userId: string, user: Partial<UserAssignment>): Promise<AxiosResponse<ApiResponse>> =>
    api.put(`/users/${userId}`, user),

  deleteUser: (userId: string): Promise<AxiosResponse<ApiResponse>> =>
    api.delete(`/users/${userId}`),
};

// Team management API endpoints  
export const teamApi = {
  getTeams: (): Promise<AxiosResponse<Record<string, Team>>> =>
    api.get('/teams'),

  createTeam: (team: Omit<Team, 'metadata'>): Promise<AxiosResponse<ApiResponse>> =>
    api.post('/teams', team),

  getTeam: (teamId: string): Promise<AxiosResponse<Team>> =>
    api.get(`/teams/${teamId}`),

  updateTeam: (teamId: string, team: Partial<Team>): Promise<AxiosResponse<ApiResponse>> =>
    api.put(`/teams/${teamId}`, team),

  deleteTeam: (teamId: string): Promise<AxiosResponse<ApiResponse>> =>
    api.delete(`/teams/${teamId}`),
};

// Audit API endpoints
export const auditApi = {
  getAuditLog: (params?: {
    start_date?: string;
    end_date?: string;
    user_id?: string;
    action?: string;
    resource?: string;
    limit?: number;
    offset?: number;
  }): Promise<AxiosResponse<{
    entries: AuditEntry[];
    total: number;
    limit: number;
    offset: number;
  }>> =>
    api.get('/audit', { params }),

  exportAuditLog: (format: 'csv' | 'json', params?: {
    start_date?: string;
    end_date?: string;
    user_id?: string;
    action?: string;
    resource?: string;
  }): Promise<AxiosResponse<Blob>> =>
    api.get('/audit/export', {
      params: { format, ...params },
      responseType: 'blob',
    }),
};

// Utility API endpoints
export const utilityApi = {
  getPermissions: (): Promise<AxiosResponse<Permission[]>> =>
    api.get('/permissions'),

  getHealth: (): Promise<AxiosResponse<{
    status: string;
    timestamp: string;
    version: string;
    services: Record<string, string>;
  }>> =>
    api.get('/health'),

  getVersion: (): Promise<AxiosResponse<{
    version: string;
    api_version: string;
    build_time: string;
  }>> =>
    api.get('/version'),
};

export default api;