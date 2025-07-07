# Amp UI Configuration Management - Component Specifications

## Overview

This document provides detailed specifications for React components used in the Amp UI Configuration Management system. All components should follow Amp's design system and be fully accessible.

## Core Components

### 1. ConfigurationDashboard

**Purpose**: Main dashboard for configuration management
**Location**: `src/components/configuration/ConfigurationDashboard.tsx`

```typescript
interface ConfigurationDashboardProps {
  currentUser: User;
  permissions: Permission[];
  onConfigurationChange?: (config: Configuration) => void;
}
```

**Features**:
- Status overview with real-time updates
- Quick action buttons
- Tab navigation for different sections
- Role-based visibility of actions

**State Management**:
- Uses React Query for server state
- Local state for UI interactions
- Context for user permissions

### 2. GlobalConfigurationPanel

**Purpose**: Global settings management
**Location**: `src/components/configuration/GlobalConfigurationPanel.tsx`

```typescript
interface GlobalConfigurationPanelProps {
  configuration: GlobalConfiguration;
  isEditable: boolean;
  onSave: (config: GlobalConfiguration) => Promise<void>;
  onTest: (config: GlobalConfiguration) => Promise<TestResult>;
}
```

**Key Features**:
- MCP server configuration
- UI preferences
- Real-time validation
- Test connection functionality

### 3. RepositoryConfigurationPanel

**Purpose**: Repository-specific settings
**Location**: `src/components/configuration/RepositoryConfigurationPanel.tsx`

```typescript
interface RepositoryConfigurationPanelProps {
  repositoryId: string;
  configuration: RepositoryConfiguration;
  globalConfiguration: GlobalConfiguration;
  onSave: (config: RepositoryConfiguration) => Promise<void>;
  onInheritanceChange: (inherit: boolean) => void;
}
```

**Key Features**:
- Inheritance toggle from global settings
- Override management
- Command allowlist editor
- Environment-specific settings

### 4. PermissionManager

**Purpose**: Role and user management
**Location**: `src/components/configuration/PermissionManager.tsx`

```typescript
interface PermissionManagerProps {
  roles: Role[];
  users: User[];
  onRoleCreate: (role: CreateRoleRequest) => Promise<void>;
  onRoleUpdate: (roleId: string, updates: Partial<Role>) => Promise<void>;
  onUserAssign: (userId: string, roleId: string) => Promise<void>;
}
```

**Key Features**:
- Role creation and editing
- User assignment interface
- Permission matrix view
- Invitation management

### 5. ConfigurationEditor

**Purpose**: Modal editor for configuration
**Location**: `src/components/configuration/ConfigurationEditor.tsx`

```typescript
interface ConfigurationEditorProps {
  mode: 'guided' | 'advanced' | 'json';
  configuration: Configuration;
  schema: JSONSchema;
  onSave: (config: Configuration) => Promise<void>;
  onCancel: () => void;
  onTest: (config: Configuration) => Promise<TestResult>;
}
```

**Key Features**:
- Multiple editing modes
- Real-time JSON schema validation
- Syntax highlighting for JSON mode
- Test before save functionality

### 6. AuditLogViewer

**Purpose**: Display configuration change history
**Location**: `src/components/configuration/AuditLogViewer.tsx`

```typescript
interface AuditLogViewerProps {
  logs: AuditLogEntry[];
  filters: AuditLogFilters;
  onFilterChange: (filters: AuditLogFilters) => void;
  onExport: (format: 'csv' | 'json') => void;
  onRollback?: (logId: string) => Promise<void>;
}
```

**Key Features**:
- Filtering and search
- Diff visualization
- Export functionality
- Rollback capabilities (if permitted)

## Form Components

### ConfigurationField

**Purpose**: Reusable form field with validation
**Location**: `src/components/form/ConfigurationField.tsx`

```typescript
interface ConfigurationFieldProps {
  name: string;
  label: string;
  type: 'text' | 'number' | 'boolean' | 'select' | 'multiselect' | 'json';
  value: any;
  onChange: (value: any) => void;
  validation?: ValidationRule[];
  help?: string;
  required?: boolean;
  disabled?: boolean;
}
```

### AllowlistEditor

**Purpose**: Specialized editor for command allowlists
**Location**: `src/components/form/AllowlistEditor.tsx`

```typescript
interface AllowlistEditorProps {
  patterns: string[];
  onChange: (patterns: string[]) => void;
  suggestions?: string[];
  validation?: (pattern: string) => ValidationResult;
}
```

**Features**:
- Pattern validation
- Wildcard support
- Auto-completion
- Pattern testing

### JSONSchemaEditor

**Purpose**: JSON editor with schema validation
**Location**: `src/components/form/JSONSchemaEditor.tsx`

```typescript
interface JSONSchemaEditorProps {
  value: object;
  schema: JSONSchema;
  onChange: (value: object) => void;
  onValidationChange: (errors: ValidationError[]) => void;
  theme?: 'light' | 'dark';
}
```

## UI Components

### StatusIndicator

**Purpose**: Show configuration status
**Location**: `src/components/ui/StatusIndicator.tsx`

```typescript
interface StatusIndicatorProps {
  status: 'active' | 'inactive' | 'error' | 'testing';
  label?: string;
  details?: string;
  showIcon?: boolean;
}
```

### PermissionBadge

**Purpose**: Display user permissions
**Location**: `src/components/ui/PermissionBadge.tsx`

```typescript
interface PermissionBadgeProps {
  permission: Permission;
  variant?: 'default' | 'compact';
  showTooltip?: boolean;
}
```

### ConfigurationCard

**Purpose**: Card layout for configuration sections
**Location**: `src/components/ui/ConfigurationCard.tsx`

```typescript
interface ConfigurationCardProps {
  title: string;
  description?: string;
  status?: 'active' | 'warning' | 'error';
  actions?: Action[];
  children: React.ReactNode;
  collapsible?: boolean;
  defaultExpanded?: boolean;
}
```

## Hooks

### useConfiguration

**Purpose**: Manage configuration state
**Location**: `src/hooks/useConfiguration.ts`

```typescript
function useConfiguration(repositoryId?: string) {
  return {
    configuration: Configuration | null;
    isLoading: boolean;
    error: Error | null;
    updateConfiguration: (updates: Partial<Configuration>) => Promise<void>;
    testConfiguration: (config: Configuration) => Promise<TestResult>;
    resetToGlobal: () => Promise<void>;
  };
}
```

### usePermissions

**Purpose**: Manage user permissions
**Location**: `src/hooks/usePermissions.ts`

```typescript
function usePermissions(userId: string) {
  return {
    permissions: Permission[];
    hasPermission: (action: string, resource?: string) => boolean;
    canEdit: (configType: 'global' | 'repository') => boolean;
    canManageUsers: () => boolean;
  };
}
```

### useAuditLog

**Purpose**: Manage audit log data
**Location**: `src/hooks/useAuditLog.ts`

```typescript
function useAuditLog(filters?: AuditLogFilters) {
  return {
    logs: AuditLogEntry[];
    isLoading: boolean;
    error: Error | null;
    loadMore: () => void;
    export: (format: 'csv' | 'json') => Promise<void>;
    rollback: (logId: string) => Promise<void>;
  };
}
```

## Context Providers

### ConfigurationProvider

**Purpose**: Provide configuration context
**Location**: `src/context/ConfigurationContext.tsx`

```typescript
interface ConfigurationContextValue {
  globalConfiguration: GlobalConfiguration | null;
  repositoryConfigurations: Record<string, RepositoryConfiguration>;
  currentUser: User;
  permissions: Permission[];
  isLoading: boolean;
  updateGlobalConfiguration: (config: GlobalConfiguration) => Promise<void>;
  updateRepositoryConfiguration: (repoId: string, config: RepositoryConfiguration) => Promise<void>;
}
```

## Types and Interfaces

### Configuration Types

```typescript
interface Configuration {
  version: string;
  global: GlobalConfiguration;
  repositories: Record<string, RepositoryConfiguration>;
  roles: Record<string, Role>;
  users: Record<string, UserAssignment>;
  teams?: Record<string, Team>;
  metadata: ConfigurationMetadata;
}

interface GlobalConfiguration {
  mcpServers: Record<string, MCPServerConfig>;
  ui: UIPreferences;
  security: SecuritySettings;
  features: FeatureFlags;
}

interface RepositoryConfiguration {
  inherit: boolean;
  overrides: Partial<GlobalConfiguration>;
  environment: EnvironmentSettings;
  security: SecurityOverrides;
}

interface MCPServerConfig {
  command: string;
  args: string[];
  allowlist: string[];
  timeout: number;
  enabled: boolean;
  environment?: Record<string, string>;
}
```

### Permission Types

```typescript
interface Permission {
  id: string;
  name: string;
  description: string;
  resource: string;
  actions: string[];
}

interface Role {
  id: string;
  name: string;
  description: string;
  permissions: Permission[];
  isSystem: boolean;
}

interface User {
  id: string;
  email: string;
  name: string;
  roles: string[];
  status: 'active' | 'inactive' | 'pending';
}
```

### Audit Types

```typescript
interface AuditLogEntry {
  id: string;
  timestamp: Date;
  userId: string;
  action: string;
  resource: string;
  changes: ConfigurationChange[];
  metadata: AuditMetadata;
}

interface ConfigurationChange {
  path: string;
  oldValue: any;
  newValue: any;
  operation: 'create' | 'update' | 'delete';
}
```

## Styling Guidelines

### Theme Integration

Components should use Amp's design system tokens:

```typescript
// Use design tokens
const theme = {
  colors: {
    primary: 'var(--amp-color-primary)',
    secondary: 'var(--amp-color-secondary)',
    success: 'var(--amp-color-success)',
    warning: 'var(--amp-color-warning)',
    error: 'var(--amp-color-error)',
  },
  spacing: {
    xs: 'var(--amp-spacing-xs)',
    sm: 'var(--amp-spacing-sm)',
    md: 'var(--amp-spacing-md)',
    lg: 'var(--amp-spacing-lg)',
    xl: 'var(--amp-spacing-xl)',
  },
  typography: {
    fontFamily: 'var(--amp-font-family)',
    fontSize: 'var(--amp-font-size-base)',
    lineHeight: 'var(--amp-line-height-base)',
  },
};
```

### Responsive Design

```typescript
const breakpoints = {
  mobile: '(max-width: 768px)',
  tablet: '(max-width: 1024px)',
  desktop: '(min-width: 1025px)',
};
```

### Component Styling

```typescript
// Use styled-components or CSS modules
const StyledConfigurationCard = styled.div`
  background: var(--amp-color-surface);
  border: 1px solid var(--amp-color-border);
  border-radius: var(--amp-border-radius);
  padding: var(--amp-spacing-md);
  margin-bottom: var(--amp-spacing-sm);
  
  &:hover {
    box-shadow: var(--amp-shadow-hover);
  }
  
  @media ${breakpoints.mobile} {
    padding: var(--amp-spacing-sm);
    margin-bottom: var(--amp-spacing-xs);
  }
`;
```

## Testing Strategy

### Unit Tests

Each component should have corresponding test files:

```typescript
// ConfigurationDashboard.test.tsx
import { render, screen, fireEvent } from '@testing-library/react';
import { ConfigurationDashboard } from './ConfigurationDashboard';

describe('ConfigurationDashboard', () => {
  it('renders configuration status', () => {
    render(<ConfigurationDashboard {...defaultProps} />);
    expect(screen.getByText('Configuration Active')).toBeInTheDocument();
  });

  it('handles configuration updates', async () => {
    const onUpdate = jest.fn();
    render(<ConfigurationDashboard {...defaultProps} onConfigurationChange={onUpdate} />);
    
    fireEvent.click(screen.getByText('Edit'));
    // ... test configuration update flow
  });
});
```

### Integration Tests

```typescript
// ConfigurationFlow.integration.test.tsx
describe('Configuration Management Flow', () => {
  it('allows user to update global configuration', async () => {
    // Test complete user flow from dashboard to save
  });

  it('enforces permission-based access', async () => {
    // Test that users without permissions cannot access certain features
  });
});
```

### Accessibility Tests

```typescript
// ConfigurationDashboard.a11y.test.tsx
import { axe, toHaveNoViolations } from 'jest-axe';

expect.extend(toHaveNoViolations);

describe('ConfigurationDashboard Accessibility', () => {
  it('has no accessibility violations', async () => {
    const { container } = render(<ConfigurationDashboard {...defaultProps} />);
    const results = await axe(container);
    expect(results).toHaveNoViolations();
  });

  it('supports keyboard navigation', () => {
    render(<ConfigurationDashboard {...defaultProps} />);
    // Test tab order and keyboard interactions
  });
});
```

## Performance Considerations

### Code Splitting

```typescript
// Lazy load heavy components
const AuditLogViewer = lazy(() => import('./AuditLogViewer'));
const JSONSchemaEditor = lazy(() => import('./form/JSONSchemaEditor'));
```

### Memoization

```typescript
// Memoize expensive computations
const ConfigurationCard = memo(({ configuration, ...props }) => {
  const isValid = useMemo(() => 
    validateConfiguration(configuration), 
    [configuration]
  );

  return (
    <Card isValid={isValid} {...props}>
      {/* Card content */}
    </Card>
  );
});
```

### Virtual Scrolling

For large lists (audit logs, user lists), implement virtual scrolling:

```typescript
import { FixedSizeList as List } from 'react-window';

const AuditLogList = ({ logs }) => (
  <List
    height={400}
    itemCount={logs.length}
    itemSize={80}
    itemData={logs}
  >
    {AuditLogItem}
  </List>
);
```

## Security Considerations

### Input Validation

All user inputs must be validated both client and server-side:

```typescript
const validateConfigurationField = (value: any, schema: JSONSchema) => {
  // JSON Schema validation
  // XSS prevention
  // Path traversal prevention
  return validationResult;
};
```

### Permission Checks

Implement permission checks at component level:

```typescript
const ConfigurationEditor = ({ configuration, userPermissions }) => {
  const canEdit = usePermissions().canEdit('global');
  
  if (!canEdit) {
    return <PermissionDenied />;
  }
  
  return <Editor configuration={configuration} />;
};
```

### Audit Logging

Log all configuration changes:

```typescript
const useConfigurationUpdate = () => {
  return useMutation(
    async (config: Configuration) => {
      const result = await updateConfiguration(config);
      await logAuditEvent({
        action: 'configuration.update',
        resource: 'global',
        changes: getConfigurationDiff(oldConfig, config),
      });
      return result;
    }
  );
};
```

This specification provides a comprehensive foundation for implementing the Amp UI Configuration Management system components.