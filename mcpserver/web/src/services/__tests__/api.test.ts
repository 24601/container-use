import { describe, it, expect, beforeEach, vi } from 'vitest';
import { server } from '../../test/mocks/server';
import { http, HttpResponse } from 'msw';
import {
  configurationApi,
  roleApi,
  userApi,
  teamApi,
  auditApi,
  utilityApi,
} from '../api';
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
} from '../../test/mocks/data';

describe('API Service', () => {
  beforeEach(() => {
    // Clear localStorage before each test
    localStorage.clear();
    vi.clearAllMocks();
  });

  describe('configurationApi', () => {
    it('should get complete configuration', async () => {
      const response = await configurationApi.getConfiguration();
      expect(response.data).toEqual(mockConfiguration);
    });

    it('should update complete configuration', async () => {
      const response = await configurationApi.updateConfiguration(mockConfiguration);
      expect(response.data).toEqual({
        success: true,
        message: 'Configuration updated successfully',
      });
    });

    it('should get global configuration', async () => {
      const response = await configurationApi.getGlobalConfiguration();
      expect(response.data).toEqual(mockGlobalConfiguration);
    });

    it('should update global configuration', async () => {
      const response = await configurationApi.updateGlobalConfiguration(mockGlobalConfiguration);
      expect(response.data).toEqual({
        success: true,
        message: 'Global configuration updated successfully',
      });
    });

    it('should get repository configuration', async () => {
      const response = await configurationApi.getRepositoryConfiguration('repo-1');
      expect(response.data).toEqual(mockRepositoryConfiguration);
    });

    it('should return 404 for non-existent repository', async () => {
      await expect(
        configurationApi.getRepositoryConfiguration('non-existent')
      ).rejects.toThrow();
    });

    it('should update repository configuration', async () => {
      const response = await configurationApi.updateRepositoryConfiguration(
        'repo-1',
        mockRepositoryConfiguration
      );
      expect(response.data).toEqual({
        success: true,
        message: 'Repository repo-1 configuration updated successfully',
      });
    });

    it('should delete repository configuration', async () => {
      const response = await configurationApi.deleteRepositoryConfiguration('repo-1');
      expect(response.data).toEqual({
        success: true,
        message: 'Repository repo-1 configuration deleted successfully',
      });
    });

    it('should test configuration successfully', async () => {
      const response = await configurationApi.testConfiguration(mockConfiguration);
      expect(response.data).toEqual(mockTestResult);
    });

    it('should fail configuration test with invalid config', async () => {
      const invalidConfig = { ...mockConfiguration, version: undefined };
      
      await expect(
        configurationApi.testConfiguration(invalidConfig as any)
      ).rejects.toThrow();
    });
  });

  describe('roleApi', () => {
    it('should get all roles', async () => {
      const response = await roleApi.getRoles();
      expect(response.data).toEqual(mockRoles);
    });

    it('should create a new role', async () => {
      const newRole = {
        id: 'new-role',
        name: 'New Role',
        description: 'A new role',
        permissions: [],
        isSystem: false,
      };
      
      const response = await roleApi.createRole(newRole);
      expect(response.data).toEqual({
        success: true,
        message: 'Role created successfully',
      });
    });

    it('should get a specific role', async () => {
      const response = await roleApi.getRole('admin');
      expect(response.data).toEqual(mockRoles.admin);
    });

    it('should return 404 for non-existent role', async () => {
      await expect(roleApi.getRole('non-existent')).rejects.toThrow();
    });

    it('should update a role', async () => {
      const roleUpdate = { name: 'Updated Admin' };
      const response = await roleApi.updateRole('admin', roleUpdate);
      expect(response.data).toEqual({
        success: true,
        message: 'Role admin updated successfully',
      });
    });

    it('should delete a role', async () => {
      // First create a non-system role to delete
      server.use(
        http.get('/api/roles/custom-role', () => {
          return HttpResponse.json({
            ...mockRoles.admin,
            id: 'custom-role',
            isSystem: false,
          });
        })
      );

      const response = await roleApi.deleteRole('custom-role');
      expect(response.data).toEqual({
        success: true,
        message: 'Role custom-role deleted successfully',
      });
    });

    it('should prevent deletion of system roles', async () => {
      await expect(roleApi.deleteRole('admin')).rejects.toThrow();
    });
  });

  describe('userApi', () => {
    it('should get all users', async () => {
      const response = await userApi.getUsers();
      expect(response.data).toEqual(mockUsers);
    });

    it('should create a new user', async () => {
      const newUser = {
        userId: 'new-user',
        email: 'new@example.com',
        name: 'New User',
        roles: ['user'],
        status: 'active',
      };
      
      const response = await userApi.createUser(newUser);
      expect(response.data).toEqual({
        success: true,
        message: 'User created successfully',
      });
    });

    it('should get a specific user', async () => {
      const response = await userApi.getUser('user-1');
      expect(response.data).toEqual(mockUsers['user-1']);
    });

    it('should return 404 for non-existent user', async () => {
      await expect(userApi.getUser('non-existent')).rejects.toThrow();
    });

    it('should update a user', async () => {
      const userUpdate = { name: 'Updated User' };
      const response = await userApi.updateUser('user-1', userUpdate);
      expect(response.data).toEqual({
        success: true,
        message: 'User user-1 updated successfully',
      });
    });

    it('should delete a user', async () => {
      const response = await userApi.deleteUser('user-1');
      expect(response.data).toEqual({
        success: true,
        message: 'User user-1 deleted successfully',
      });
    });
  });

  describe('teamApi', () => {
    it('should get all teams', async () => {
      const response = await teamApi.getTeams();
      expect(response.data).toEqual(mockTeams);
    });

    it('should create a new team', async () => {
      const newTeam = {
        id: 'new-team',
        name: 'New Team',
        description: 'A new team',
        members: [],
        settings: {
          sharedRepositories: [],
          defaultRole: 'user',
          allowOverrides: false,
        },
      };
      
      const response = await teamApi.createTeam(newTeam);
      expect(response.data).toEqual({
        success: true,
        message: 'Team created successfully',
      });
    });

    it('should get a specific team', async () => {
      const response = await teamApi.getTeam('team-1');
      expect(response.data).toEqual(mockTeams['team-1']);
    });

    it('should return 404 for non-existent team', async () => {
      await expect(teamApi.getTeam('non-existent')).rejects.toThrow();
    });

    it('should update a team', async () => {
      const teamUpdate = { name: 'Updated Team' };
      const response = await teamApi.updateTeam('team-1', teamUpdate);
      expect(response.data).toEqual({
        success: true,
        message: 'Team team-1 updated successfully',
      });
    });

    it('should delete a team', async () => {
      const response = await teamApi.deleteTeam('team-1');
      expect(response.data).toEqual({
        success: true,
        message: 'Team team-1 deleted successfully',
      });
    });
  });

  describe('auditApi', () => {
    it('should get audit log', async () => {
      const response = await auditApi.getAuditLog();
      expect(response.data.entries).toEqual(mockAuditEntries);
      expect(response.data.total).toBe(mockAuditEntries.length);
    });

    it('should get audit log with pagination', async () => {
      const response = await auditApi.getAuditLog({ limit: 1, offset: 0 });
      expect(response.data.entries).toHaveLength(1);
      expect(response.data.limit).toBe(1);
      expect(response.data.offset).toBe(0);
    });

    it('should export audit log as JSON', async () => {
      const response = await auditApi.exportAuditLog('json');
      expect(response.data).toEqual(mockAuditEntries);
    });

    it('should export audit log as CSV', async () => {
      const response = await auditApi.exportAuditLog('csv');
      expect(response.data).toContain('timestamp,userId,action,resource');
    });
  });

  describe('utilityApi', () => {
    it('should get permissions', async () => {
      const response = await utilityApi.getPermissions();
      expect(response.data).toEqual(mockPermissions);
    });

    it('should get health status', async () => {
      const response = await utilityApi.getHealth();
      expect(response.data).toEqual(mockHealthStatus);
    });

    it('should get version info', async () => {
      const response = await utilityApi.getVersion();
      expect(response.data).toEqual(mockVersionInfo);
    });
  });

  describe('Error Handling', () => {
    it('should handle 500 errors', async () => {
      server.use(
        http.get('/api/configuration', () => {
          return HttpResponse.json({ error: 'Internal server error' }, { status: 500 });
        })
      );

      await expect(configurationApi.getConfiguration()).rejects.toThrow();
    });

    it('should handle 401 errors and redirect to login', async () => {
      // Mock window.location.href
      const originalLocation = window.location;
      delete (window as any).location;
      window.location = { ...originalLocation, href: '' };

      server.use(
        http.get('/api/configuration', () => {
          return HttpResponse.json({ error: 'Unauthorized' }, { status: 401 });
        })
      );

      await expect(configurationApi.getConfiguration()).rejects.toThrow();
      expect(window.location.href).toBe('/login');
      expect(localStorage.getItem('auth_token')).toBeNull();

      // Restore original location
      window.location = originalLocation;
    });

    it('should handle structured API errors', async () => {
      server.use(
        http.get('/api/configuration', () => {
          return HttpResponse.json({
            type: 'validation_error',
            message: 'Configuration validation failed',
            details: { field: 'version' },
            code: 'CONFIG_VALIDATION_ERROR',
            requestId: 'req-123',
            timestamp: '2023-12-01T12:00:00Z',
            suggestions: ['Fix the version field'],
          }, { status: 400 });
        })
      );

      try {
        await configurationApi.getConfiguration();
        expect.fail('Should have thrown an error');
      } catch (error: any) {
        expect(error.apiError).toBeDefined();
        expect(error.apiError.type).toBe('validation_error');
        expect(error.apiError.message).toBe('Configuration validation failed');
        expect(error.apiError.suggestions).toEqual(['Fix the version field']);
      }
    });

    it('should add authorization header when token is available', async () => {
      localStorage.setItem('auth_token', 'test-token');
      
      // Mock the API call to capture the request
      let capturedRequest: any = null;
      server.use(
        http.get('/api/configuration', ({ request }) => {
          capturedRequest = request;
          return HttpResponse.json(mockConfiguration);
        })
      );

      await configurationApi.getConfiguration();
      
      expect(capturedRequest.headers.get('Authorization')).toBe('Bearer test-token');
    });
  });
});