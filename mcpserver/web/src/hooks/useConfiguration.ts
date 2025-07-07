import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'react-hot-toast';
import {
  configurationApi,
  roleApi,
  userApi,
  teamApi,
  auditApi,
  utilityApi
} from '../services/api';
import {
  Configuration,
  GlobalConfiguration,
  RepositoryConfiguration,
  ConfigRole,
  UserAssignment,
  Team,
} from '../types/configuration';

// Enhanced error handling utilities
const handleApiError = (error: any, defaultMessage: string) => {
  if (error.apiError) {
    // Handle structured API errors
    const { message, suggestions = [] } = error.apiError;
    
    // Show main error message
    toast.error(message || defaultMessage);
    
    // Show suggestions if available
    if (suggestions.length > 0) {
      suggestions.forEach((suggestion: string, index: number) => {
        setTimeout(() => {
          toast(suggestion, {
            icon: '💡',
            duration: 4000,
          });
        }, 500 * (index + 1)); // Stagger suggestion toasts
      });
    }
  } else {
    // Fallback to basic error handling
    toast.error(error.response?.data?.message || defaultMessage);
  }
};

const handleApiSuccess = (response: any, defaultMessage: string) => {
  toast.success(response.data?.message || defaultMessage);
};

// Configuration hooks
export const useConfiguration = () => {
  return useQuery(['configuration'], () => configurationApi.getConfiguration(), {
    staleTime: 5 * 60 * 1000, // 5 minutes
    cacheTime: 10 * 60 * 1000, // 10 minutes
    refetchOnWindowFocus: false,
  });
};

export const useUpdateConfiguration = () => {
  const queryClient = useQueryClient();
  
  return useMutation(
    (config: Configuration) => configurationApi.updateConfiguration(config),
    {
      onSuccess: (response: any) => {
        queryClient.invalidateQueries(['configuration']);
        handleApiSuccess(response, 'Configuration updated successfully');
      },
      onError: (error: any) => {
        handleApiError(error, 'Failed to update configuration');
      },
    }
  );
};

export const useGlobalConfiguration = () => {
  return useQuery(['globalConfiguration'], () => configurationApi.getGlobalConfiguration(), {
    staleTime: 5 * 60 * 1000,
    cacheTime: 10 * 60 * 1000,
  });
};

export const useUpdateGlobalConfiguration = () => {
  const queryClient = useQueryClient();
  
  return useMutation(
    (config: GlobalConfiguration) => configurationApi.updateGlobalConfiguration(config),
    {
      onSuccess: (response: any) => {
        queryClient.invalidateQueries(['globalConfiguration', 'configuration']);
        handleApiSuccess(response, 'Global configuration updated successfully');
      },
      onError: (error: any) => {
        handleApiError(error, 'Failed to update global configuration');
      },
    }
  );
};

export const useRepositoryConfiguration = (repoId: string) => {
  return useQuery(
    ['repositoryConfiguration', repoId],
    () => configurationApi.getRepositoryConfiguration(repoId),
    {
      enabled: !!repoId,
      staleTime: 5 * 60 * 1000,
      cacheTime: 10 * 60 * 1000,
    }
  );
};

export const useUpdateRepositoryConfiguration = () => {
  const queryClient = useQueryClient();
  
  return useMutation(
    ({ repoId, config }: { repoId: string; config: RepositoryConfiguration }) =>
      configurationApi.updateRepositoryConfiguration(repoId, config),
    {
      onSuccess: (response: any, { repoId }: any) => {
        queryClient.invalidateQueries(['repositoryConfiguration', repoId]);
        queryClient.invalidateQueries(['configuration']);
        handleApiSuccess(response, 'Repository configuration updated successfully');
      },
      onError: (error: any) => {
        handleApiError(error, 'Failed to update repository configuration');
      },
    }
  );
};

export const useDeleteRepositoryConfiguration = () => {
  const queryClient = useQueryClient();
  
  return useMutation(
    (repoId: string) => configurationApi.deleteRepositoryConfiguration(repoId),
    {
      onSuccess: (response: any, repoId: any) => {
        queryClient.invalidateQueries(['repositoryConfiguration', repoId]);
        queryClient.invalidateQueries(['configuration']);
        handleApiSuccess(response, 'Repository configuration deleted successfully');
      },
      onError: (error: any) => {
        handleApiError(error, 'Failed to delete repository configuration');
      },
    }
  );
};

export const useTestConfiguration = () => {
  return useMutation(
    (config: Configuration) => configurationApi.testConfiguration(config),
    {
      onSuccess: (response: any) => {
        if (response.data.success) {
          handleApiSuccess(response, 'Configuration test passed');
        } else {
          toast.error(response.data.message || 'Configuration test failed');
        }
      },
      onError: (error: any) => {
        handleApiError(error, 'Configuration test failed');
      },
    }
  );
};

// Role management hooks
export const useRoles = () => {
  return useQuery(['roles'], () => roleApi.getRoles(), {
    staleTime: 5 * 60 * 1000,
    cacheTime: 10 * 60 * 1000,
  });
};

export const useCreateRole = () => {
  const queryClient = useQueryClient();
  
  return useMutation(
    (role: Omit<ConfigRole, 'createdAt' | 'updatedAt'>) => roleApi.createRole(role),
    {
      onSuccess: (response: any) => {
        queryClient.invalidateQueries(['roles']);
        handleApiSuccess(response, 'Role created successfully');
      },
      onError: (error: any) => {
        handleApiError(error, 'Failed to create role');
      },
    }
  );
};

export const useUpdateRole = () => {
  const queryClient = useQueryClient();
  
  return useMutation(
    ({ roleId, role }: { roleId: string; role: Partial<ConfigRole> }) =>
      roleApi.updateRole(roleId, role),
    {
      onSuccess: (response: any) => {
        queryClient.invalidateQueries(['roles']);
        handleApiSuccess(response, 'Role updated successfully');
      },
      onError: (error: any) => {
        handleApiError(error, 'Failed to update role');
      },
    }
  );
};

export const useDeleteRole = () => {
  const queryClient = useQueryClient();
  
  return useMutation(
    (roleId: string) => roleApi.deleteRole(roleId),
    {
      onSuccess: (response: any) => {
        queryClient.invalidateQueries(['roles']);
        handleApiSuccess(response, 'Role deleted successfully');
      },
      onError: (error: any) => {
        handleApiError(error, 'Failed to delete role');
      },
    }
  );
};

// User management hooks
export const useUsers = () => {
  return useQuery(['users'], () => userApi.getUsers(), {
    staleTime: 5 * 60 * 1000,
    cacheTime: 10 * 60 * 1000,
  });
};

export const useCreateUser = () => {
  const queryClient = useQueryClient();
  
  return useMutation(
    (user: Omit<UserAssignment, 'createdAt' | 'updatedAt'>) => userApi.createUser(user),
    {
      onSuccess: (response: any) => {
        queryClient.invalidateQueries(['users']);
        handleApiSuccess(response, 'User created successfully');
      },
      onError: (error: any) => {
        handleApiError(error, 'Failed to create user');
      },
    }
  );
};

export const useUpdateUser = () => {
  const queryClient = useQueryClient();
  
  return useMutation(
    ({ userId, user }: { userId: string; user: Partial<UserAssignment> }) =>
      userApi.updateUser(userId, user),
    {
      onSuccess: (response: any) => {
        queryClient.invalidateQueries(['users']);
        handleApiSuccess(response, 'User updated successfully');
      },
      onError: (error: any) => {
        handleApiError(error, 'Failed to update user');
      },
    }
  );
};

export const useDeleteUser = () => {
  const queryClient = useQueryClient();
  
  return useMutation(
    (userId: string) => userApi.deleteUser(userId),
    {
      onSuccess: (response: any) => {
        queryClient.invalidateQueries(['users']);
        handleApiSuccess(response, 'User deleted successfully');
      },
      onError: (error: any) => {
        handleApiError(error, 'Failed to delete user');
      },
    }
  );
};

// Team management hooks
export const useTeams = () => {
  return useQuery(['teams'], () => teamApi.getTeams(), {
    staleTime: 5 * 60 * 1000,
    cacheTime: 10 * 60 * 1000,
  });
};

export const useCreateTeam = () => {
  const queryClient = useQueryClient();
  
  return useMutation(
    (team: Omit<Team, 'metadata'>) => teamApi.createTeam(team),
    {
      onSuccess: (response: any) => {
        queryClient.invalidateQueries(['teams']);
        handleApiSuccess(response, 'Team created successfully');
      },
      onError: (error: any) => {
        handleApiError(error, 'Failed to create team');
      },
    }
  );
};

export const useUpdateTeam = () => {
  const queryClient = useQueryClient();
  
  return useMutation(
    ({ teamId, team }: { teamId: string; team: Partial<Team> }) =>
      teamApi.updateTeam(teamId, team),
    {
      onSuccess: (response: any) => {
        queryClient.invalidateQueries(['teams']);
        handleApiSuccess(response, 'Team updated successfully');
      },
      onError: (error: any) => {
        handleApiError(error, 'Failed to update team');
      },
    }
  );
};

export const useDeleteTeam = () => {
  const queryClient = useQueryClient();
  
  return useMutation(
    (teamId: string) => teamApi.deleteTeam(teamId),
    {
      onSuccess: (response: any) => {
        queryClient.invalidateQueries(['teams']);
        handleApiSuccess(response, 'Team deleted successfully');
      },
      onError: (error: any) => {
        handleApiError(error, 'Failed to delete team');
      },
    }
  );
};

// Audit hooks
export const useAuditLog = (params?: {
  start_date?: string;
  end_date?: string;
  user_id?: string;
  action?: string;
  resource?: string;
  limit?: number;
  offset?: number;
}) => {
  return useQuery(['auditLog', params], () => auditApi.getAuditLog(params), {
    keepPreviousData: true,
    staleTime: 1 * 60 * 1000, // 1 minute
  });
};

export const useExportAuditLog = () => {
  return useMutation(
    ({ format, params }: {
      format: 'csv' | 'json';
      params?: {
        start_date?: string;
        end_date?: string;
        user_id?: string;
        action?: string;
        resource?: string;
      };
    }) => auditApi.exportAuditLog(format, params),
    {
      onSuccess: (response: any, { format }: any) => {
        // Create download link
        const url = window.URL.createObjectURL(new Blob([response.data]));
        const link = document.createElement('a');
        link.href = url;
        link.setAttribute('download', `audit_log.${format}`);
        document.body.appendChild(link);
        link.click();
        link.remove();
        window.URL.revokeObjectURL(url);
        
        toast.success('Audit log exported successfully');
      },
      onError: (error: any) => {
        handleApiError(error, 'Failed to export audit log');
      },
    }
  );
};

// Utility hooks
export const usePermissions = () => {
  return useQuery(['permissions'], () => utilityApi.getPermissions(), {
    staleTime: 30 * 60 * 1000, // 30 minutes
    cacheTime: 60 * 60 * 1000, // 1 hour
  });
};

export const useHealth = () => {
  return useQuery(['health'], () => utilityApi.getHealth(), {
    refetchInterval: 30 * 1000, // 30 seconds
    staleTime: 10 * 1000, // 10 seconds
  });
};

export const useVersion = () => {
  return useQuery(['version'], () => utilityApi.getVersion(), {
    staleTime: 60 * 60 * 1000, // 1 hour
    cacheTime: 60 * 60 * 1000, // 1 hour
  });
};