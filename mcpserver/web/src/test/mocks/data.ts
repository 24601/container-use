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
} from '../../types/configuration';

// Mock permissions
export const mockPermissions: Permission[] = [
  {
    id: 'config.read',
    name: 'Read Configuration',
    description: 'Can read configuration settings',
    resource: 'configuration',
    actions: ['read'],
  },
  {
    id: 'config.write',
    name: 'Write Configuration',
    description: 'Can modify configuration settings',
    resource: 'configuration',
    actions: ['create', 'update', 'delete'],
  },
  {
    id: 'user.manage',
    name: 'Manage Users',
    description: 'Can manage user assignments and roles',
    resource: 'users',
    actions: ['create', 'read', 'update', 'delete'],
  },
];

// Mock roles
export const mockRoles: Record<string, ConfigRole> = {
  admin: {
    id: 'admin',
    name: 'Administrator',
    description: 'Full system access',
    permissions: mockPermissions,
    isSystem: true,
    createdAt: '2023-01-01T00:00:00Z',
    updatedAt: '2023-01-01T00:00:00Z',
  },
  user: {
    id: 'user',
    name: 'User',
    description: 'Basic user access',
    permissions: [mockPermissions[0]],
    isSystem: true,
    createdAt: '2023-01-01T00:00:00Z',
    updatedAt: '2023-01-01T00:00:00Z',
  },
};

// Mock users
export const mockUsers: Record<string, UserAssignment> = {
  'user-1': {
    userId: 'user-1',
    email: 'admin@example.com',
    name: 'Admin User',
    roles: ['admin'],
    status: 'active',
    createdAt: '2023-01-01T00:00:00Z',
    updatedAt: '2023-01-01T00:00:00Z',
  },
  'user-2': {
    userId: 'user-2',
    email: 'user@example.com',
    name: 'Regular User',
    roles: ['user'],
    status: 'active',
    createdAt: '2023-01-01T00:00:00Z',
    updatedAt: '2023-01-01T00:00:00Z',
  },
};

// Mock teams
export const mockTeams: Record<string, Team> = {
  'team-1': {
    id: 'team-1',
    name: 'Development Team',
    description: 'Main development team',
    members: ['user-1', 'user-2'],
    settings: {
      sharedRepositories: ['repo-1'],
      defaultRole: 'user',
      allowOverrides: true,
    },
    metadata: {
      createdBy: 'user-1',
      createdAt: '2023-01-01T00:00:00Z',
      updatedBy: 'user-1',
      updatedAt: '2023-01-01T00:00:00Z',
    },
  },
};

// Mock global configuration
export const mockGlobalConfiguration: GlobalConfiguration = {
  mcpServers: {
    'container-use': {
      command: '/usr/local/bin/cu',
      args: ['server'],
      allowlist: ['*'],
      timeout: 120,
      enabled: true,
      environment: {
        LOG_LEVEL: 'info',
      },
    },
  },
  ui: {
    theme: 'light',
    language: 'en',
    notifications: true,
    autoSave: true,
    saveDelay: 1000,
  },
  security: {
    requireAuth: true,
    sessionTimeout: 3600,
    maxConcurrentUsers: 100,
    allowedOrigins: ['http://localhost:3000'],
    rateLimiting: true,
    auditLogging: true,
  },
  features: {
    teamSharing: true,
    advancedEditor: false,
    realTimeUpdates: true,
    configurationImport: true,
    configurationExport: true,
  },
};

// Mock repository configuration
export const mockRepositoryConfiguration: RepositoryConfiguration = {
  inherit: true,
  overrides: {
    mcpServers: {
      'container-use': {
        command: '/usr/local/bin/cu',
        args: ['server', '--verbose'],
        allowlist: ['list', 'inspect'],
        timeout: 60,
        enabled: true,
      },
    },
    ui: mockGlobalConfiguration.ui,
    security: mockGlobalConfiguration.security,
    features: mockGlobalConfiguration.features,
  },
  environment: {
    maxEnvironments: 10,
    autoCleanup: true,
    cleanupDelay: 300,
    isolationLevel: 'container',
  },
  security: {
    customAllowlist: ['list', 'inspect', 'diff'],
    maxTimeout: 180,
    requireApproval: false,
  },
  metadata: {
    createdAt: '2023-01-01T00:00:00Z',
    updatedAt: '2023-01-01T00:00:00Z',
    lastAccess: '2023-12-01T00:00:00Z',
    accessCount: 42,
  },
};

// Mock full configuration
export const mockConfiguration: Configuration = {
  version: '1.0.0',
  global: mockGlobalConfiguration,
  repositories: {
    'repo-1': mockRepositoryConfiguration,
  },
  roles: mockRoles,
  users: mockUsers,
  teams: mockTeams,
  metadata: {
    createdAt: '2023-01-01T00:00:00Z',
    updatedAt: '2023-12-01T00:00:00Z',
    version: '1.0.0',
    lastBackup: '2023-11-30T00:00:00Z',
  },
};

// Mock test result
export const mockTestResult: TestResult = {
  success: true,
  message: 'Configuration is valid',
  details: {
    validationPassed: true,
    serversReachable: true,
    permissionsValid: true,
  },
};

// Mock audit entries
export const mockAuditEntries: AuditEntry[] = [
  {
    id: 'audit-1',
    timestamp: '2023-12-01T10:00:00Z',
    userId: 'user-1',
    action: 'configuration.update',
    resource: 'global',
    changes: [
      {
        path: 'ui.theme',
        oldValue: 'dark',
        newValue: 'light',
        operation: 'update',
      },
    ],
    metadata: {
      userAgent: 'Mozilla/5.0',
      ipAddress: '192.168.1.1',
    },
  },
  {
    id: 'audit-2',
    timestamp: '2023-12-01T09:30:00Z',
    userId: 'user-2',
    action: 'user.login',
    resource: 'user-2',
    changes: [],
    metadata: {
      userAgent: 'Mozilla/5.0',
      ipAddress: '192.168.1.2',
    },
  },
];

// Mock health status
export const mockHealthStatus = {
  status: 'healthy',
  timestamp: '2023-12-01T12:00:00Z',
  version: '1.0.0',
  services: {
    database: 'healthy',
    cache: 'healthy',
    mcpServers: 'healthy',
  },
};

// Mock version info
export const mockVersionInfo = {
  version: '1.0.0',
  api_version: '1.0.0',
  build_time: '2023-12-01T00:00:00Z',
};