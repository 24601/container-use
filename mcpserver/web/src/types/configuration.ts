// Configuration types matching the backend API
export interface Configuration {
  version: string;
  global: GlobalConfiguration;
  repositories: Record<string, RepositoryConfiguration>;
  roles: Record<string, ConfigRole>;
  users: Record<string, UserAssignment>;
  teams?: Record<string, Team>;
  metadata: ConfigurationMetadata;
}

export interface GlobalConfiguration {
  mcpServers: Record<string, MCPServerConfig>;
  ui: UIPreferences;
  security: SecuritySettings;
  features: FeatureFlags;
}

export interface RepositoryConfiguration {
  inherit: boolean;
  overrides?: GlobalConfiguration;
  environment: EnvironmentSettings;
  security: SecurityOverrides;
  metadata: RepositoryMetadata;
}

export interface MCPServerConfig {
  command: string;
  args: string[];
  allowlist: string[];
  timeout: number;
  enabled: boolean;
  environment?: Record<string, string>;
}

export interface UIPreferences {
  theme: 'light' | 'dark' | 'auto';
  language: string;
  notifications: boolean;
  autoSave: boolean;
  saveDelay: number;
}

export interface SecuritySettings {
  requireAuth: boolean;
  sessionTimeout: number;
  maxConcurrentUsers: number;
  allowedOrigins: string[];
  rateLimiting: boolean;
  auditLogging: boolean;
}

export interface FeatureFlags {
  teamSharing: boolean;
  advancedEditor: boolean;
  realTimeUpdates: boolean;
  configurationImport: boolean;
  configurationExport: boolean;
}

export interface EnvironmentSettings {
  maxEnvironments: number;
  autoCleanup: boolean;
  cleanupDelay: number;
  isolationLevel: string;
}

export interface SecurityOverrides {
  customAllowlist?: string[];
  maxTimeout?: number;
  requireApproval: boolean;
}

export interface ConfigRole {
  id: string;
  name: string;
  description: string;
  permissions: Permission[];
  isSystem: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface Permission {
  id: string;
  name: string;
  description: string;
  resource: string;
  actions: string[];
}

export interface UserAssignment {
  userId: string;
  email: string;
  name: string;
  roles: string[];
  status: string;
  createdAt: string;
  updatedAt: string;
}

export interface Team {
  id: string;
  name: string;
  description: string;
  members: string[];
  settings: TeamSettings;
  metadata: TeamMetadata;
}

export interface TeamSettings {
  sharedRepositories: string[];
  defaultRole: string;
  allowOverrides: boolean;
}

export interface TeamMetadata {
  createdBy: string;
  createdAt: string;
  updatedBy: string;
  updatedAt: string;
}

export interface ConfigurationMetadata {
  createdAt: string;
  updatedAt: string;
  version: string;
  lastBackup?: string;
  auditTrail?: AuditEntry[];
}

export interface RepositoryMetadata {
  createdAt: string;
  updatedAt: string;
  lastAccess: string;
  accessCount: number;
}

export interface AuditEntry {
  id: string;
  timestamp: string;
  userId: string;
  action: string;
  resource: string;
  changes: ConfigurationChange[];
  metadata: Record<string, any>;
}

export interface ConfigurationChange {
  path: string;
  oldValue: any;
  newValue: any;
  operation: string;
}

export interface TestResult {
  success: boolean;
  message: string;
  details: Record<string, any>;
  errors?: string[];
}

export interface ApiResponse<T = any> {
  success: boolean;
  message?: string;
  data?: T;
  error?: string;
}