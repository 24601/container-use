import { http, HttpResponse } from 'msw';
import {
  mockConfiguration,
  mockGlobalConfiguration,
  mockRepositoryConfiguration,
  mockRoles,
  mockUsers,
  mockTeams,
  mockPermissions,
  mockTestResult,
  mockAuditEntries,
  mockHealthStatus,
  mockVersionInfo,
} from './data';

export const handlers = [
  // Configuration endpoints
  http.get('/api/configuration', () => {
    return HttpResponse.json(mockConfiguration);
  }),

  http.put('/api/configuration', async ({ request }) => {
    const config = await request.json();
    return HttpResponse.json({ success: true, message: 'Configuration updated successfully' });
  }),

  // Global configuration endpoints
  http.get('/api/configuration/global', () => {
    return HttpResponse.json(mockGlobalConfiguration);
  }),

  http.put('/api/configuration/global', async ({ request }) => {
    const config = await request.json();
    return HttpResponse.json({ success: true, message: 'Global configuration updated successfully' });
  }),

  // Repository configuration endpoints
  http.get('/api/configuration/repository/:repoId', ({ params }) => {
    const { repoId } = params;
    if (repoId === 'repo-1') {
      return HttpResponse.json(mockRepositoryConfiguration);
    }
    return HttpResponse.json({ error: 'Repository not found' }, { status: 404 });
  }),

  http.put('/api/configuration/repository/:repoId', async ({ request, params }) => {
    const { repoId } = params;
    const config = await request.json();
    return HttpResponse.json({ success: true, message: `Repository ${repoId} configuration updated successfully` });
  }),

  http.delete('/api/configuration/repository/:repoId', ({ params }) => {
    const { repoId } = params;
    return HttpResponse.json({ success: true, message: `Repository ${repoId} configuration deleted successfully` });
  }),

  // Configuration testing
  http.post('/api/configuration/test', async ({ request }) => {
    const config = await request.json();
    // Simulate validation based on config content
    if (!config || !config.version) {
      return HttpResponse.json({
        success: false,
        message: 'Invalid configuration: missing version',
        details: {},
        errors: ['Version field is required'],
      });
    }
    return HttpResponse.json(mockTestResult);
  }),

  // Role management endpoints
  http.get('/api/roles', () => {
    return HttpResponse.json(mockRoles);
  }),

  http.post('/api/roles', async ({ request }) => {
    const role = await request.json();
    return HttpResponse.json({ success: true, message: 'Role created successfully' });
  }),

  http.get('/api/roles/:roleId', ({ params }) => {
    const { roleId } = params;
    const role = mockRoles[roleId as string];
    if (role) {
      return HttpResponse.json(role);
    }
    return HttpResponse.json({ error: 'Role not found' }, { status: 404 });
  }),

  http.put('/api/roles/:roleId', async ({ request, params }) => {
    const { roleId } = params;
    const roleUpdate = await request.json();
    return HttpResponse.json({ success: true, message: `Role ${roleId} updated successfully` });
  }),

  http.delete('/api/roles/:roleId', ({ params }) => {
    const { roleId } = params;
    if (mockRoles[roleId as string]?.isSystem) {
      return HttpResponse.json({ error: 'Cannot delete system role' }, { status: 400 });
    }
    return HttpResponse.json({ success: true, message: `Role ${roleId} deleted successfully` });
  }),

  // User management endpoints
  http.get('/api/users', () => {
    return HttpResponse.json(mockUsers);
  }),

  http.post('/api/users', async ({ request }) => {
    const user = await request.json();
    return HttpResponse.json({ success: true, message: 'User created successfully' });
  }),

  http.get('/api/users/:userId', ({ params }) => {
    const { userId } = params;
    const user = mockUsers[userId as string];
    if (user) {
      return HttpResponse.json(user);
    }
    return HttpResponse.json({ error: 'User not found' }, { status: 404 });
  }),

  http.put('/api/users/:userId', async ({ request, params }) => {
    const { userId } = params;
    const userUpdate = await request.json();
    return HttpResponse.json({ success: true, message: `User ${userId} updated successfully` });
  }),

  http.delete('/api/users/:userId', ({ params }) => {
    const { userId } = params;
    return HttpResponse.json({ success: true, message: `User ${userId} deleted successfully` });
  }),

  // Team management endpoints
  http.get('/api/teams', () => {
    return HttpResponse.json(mockTeams);
  }),

  http.post('/api/teams', async ({ request }) => {
    const team = await request.json();
    return HttpResponse.json({ success: true, message: 'Team created successfully' });
  }),

  http.get('/api/teams/:teamId', ({ params }) => {
    const { teamId } = params;
    const team = mockTeams[teamId as string];
    if (team) {
      return HttpResponse.json(team);
    }
    return HttpResponse.json({ error: 'Team not found' }, { status: 404 });
  }),

  http.put('/api/teams/:teamId', async ({ request, params }) => {
    const { teamId } = params;
    const teamUpdate = await request.json();
    return HttpResponse.json({ success: true, message: `Team ${teamId} updated successfully` });
  }),

  http.delete('/api/teams/:teamId', ({ params }) => {
    const { teamId } = params;
    return HttpResponse.json({ success: true, message: `Team ${teamId} deleted successfully` });
  }),

  // Audit endpoints
  http.get('/api/audit', ({ request }) => {
    const url = new URL(request.url);
    const limit = parseInt(url.searchParams.get('limit') || '10');
    const offset = parseInt(url.searchParams.get('offset') || '0');
    
    const filteredEntries = mockAuditEntries.slice(offset, offset + limit);
    
    return HttpResponse.json({
      entries: filteredEntries,
      total: mockAuditEntries.length,
      limit,
      offset,
    });
  }),

  http.get('/api/audit/export', ({ request }) => {
    const url = new URL(request.url);
    const format = url.searchParams.get('format') || 'json';
    
    if (format === 'csv') {
      const csv = 'timestamp,userId,action,resource\n' +
        mockAuditEntries.map(entry => 
          `${entry.timestamp},${entry.userId},${entry.action},${entry.resource}`
        ).join('\n');
      return HttpResponse.text(csv, {
        headers: {
          'Content-Type': 'text/csv',
          'Content-Disposition': 'attachment; filename=audit-log.csv',
        },
      });
    }
    
    return HttpResponse.json(mockAuditEntries, {
      headers: {
        'Content-Type': 'application/json',
        'Content-Disposition': 'attachment; filename=audit-log.json',
      },
    });
  }),

  // Utility endpoints
  http.get('/api/permissions', () => {
    return HttpResponse.json(mockPermissions);
  }),

  http.get('/api/health', () => {
    return HttpResponse.json(mockHealthStatus);
  }),

  http.get('/api/version', () => {
    return HttpResponse.json(mockVersionInfo);
  }),

  // Error simulation endpoints for testing error handling
  http.get('/api/error/500', () => {
    return HttpResponse.json({ error: 'Internal server error' }, { status: 500 });
  }),

  http.get('/api/error/401', () => {
    return HttpResponse.json({ error: 'Unauthorized' }, { status: 401 });
  }),

  http.get('/api/error/403', () => {
    return HttpResponse.json({ error: 'Forbidden' }, { status: 403 });
  }),

  http.get('/api/error/structured', () => {
    return HttpResponse.json({
      type: 'validation_error',
      message: 'Configuration validation failed',
      details: {
        field: 'mcpServers.timeout',
        value: -1,
        constraint: 'must be positive',
      },
      code: 'CONFIG_VALIDATION_ERROR',
      requestId: 'req-123',
      timestamp: '2023-12-01T12:00:00Z',
      suggestions: [
        'Set timeout to a positive value',
        'Use default timeout of 120 seconds',
      ],
    }, { status: 400 });
  }),
];