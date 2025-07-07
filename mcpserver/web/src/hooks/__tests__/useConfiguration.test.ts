import React from 'react';
import { describe, it, expect, beforeEach } from 'vitest';
import { renderHook, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import {
  useConfiguration,
  useGlobalConfiguration,
  useRepositoryConfiguration,
  useUpdateGlobalConfiguration,
  useUpdateRepositoryConfiguration,
  useDeleteRepositoryConfiguration,
  useTestConfiguration,
} from '../useConfiguration';
import {
  mockConfiguration,
  mockGlobalConfiguration,
  mockRepositoryConfiguration,
  mockTestResult,
} from '../../test/mocks/data';
import { server } from '../../test/mocks/server';
import { http, HttpResponse } from 'msw';

function createWrapper() {
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  });

  const Wrapper = ({ children }: { children: React.ReactNode }) => {
    return (
      <QueryClientProvider client={queryClient}>
        {children}
      </QueryClientProvider>
    );
  };

  return Wrapper;
}

describe('useConfiguration hooks', () => {
  beforeEach(() => {
    // Reset any request handlers that we may add during tests
    server.resetHandlers();
  });

  describe('useConfiguration', () => {
    it('should fetch complete configuration successfully', async () => {
      const { result } = renderHook(() => useConfiguration(), {
        wrapper: createWrapper(),
      });

      await waitFor(() => expect(result.current.isLoading).toBe(false));

      expect(result.current.data).toEqual(mockConfiguration);
      expect(result.current.error).toBeNull();
      expect(result.current.isSuccess).toBe(true);
    });

    it('should handle configuration fetch error', async () => {
      server.use(
        http.get('/api/configuration', () => {
          return HttpResponse.json({ error: 'Server error' }, { status: 500 });
        })
      );

      const { result } = renderHook(() => useConfiguration(), {
        wrapper: createWrapper(),
      });

      await waitFor(() => expect(result.current.isLoading).toBe(false));

      expect(result.current.data).toBeUndefined();
      expect(result.current.error).toBeTruthy();
      expect(result.current.isError).toBe(true);
    });
  });

  describe('useGlobalConfiguration', () => {
    it('should fetch global configuration successfully', async () => {
      const { result } = renderHook(() => useGlobalConfiguration(), {
        wrapper: createWrapper(),
      });

      await waitFor(() => expect(result.current.isLoading).toBe(false));

      expect(result.current.data).toEqual(mockGlobalConfiguration);
      expect(result.current.error).toBeNull();
      expect(result.current.isSuccess).toBe(true);
    });

    it('should handle global configuration fetch error', async () => {
      server.use(
        http.get('/api/configuration/global', () => {
          return HttpResponse.json({ error: 'Server error' }, { status: 500 });
        })
      );

      const { result } = renderHook(() => useGlobalConfiguration(), {
        wrapper: createWrapper(),
      });

      await waitFor(() => expect(result.current.isLoading).toBe(false));

      expect(result.current.data).toBeUndefined();
      expect(result.current.error).toBeTruthy();
      expect(result.current.isError).toBe(true);
    });
  });

  describe('useRepositoryConfiguration', () => {
    it('should fetch repository configuration successfully', async () => {
      const { result } = renderHook(() => useRepositoryConfiguration('repo-1'), {
        wrapper: createWrapper(),
      });

      await waitFor(() => expect(result.current.isLoading).toBe(false));

      expect(result.current.data).toEqual(mockRepositoryConfiguration);
      expect(result.current.error).toBeNull();
      expect(result.current.isSuccess).toBe(true);
    });

    it('should handle repository configuration fetch error', async () => {
      const { result } = renderHook(() => useRepositoryConfiguration('non-existent'), {
        wrapper: createWrapper(),
      });

      await waitFor(() => expect(result.current.isLoading).toBe(false));

      expect(result.current.data).toBeUndefined();
      expect(result.current.error).toBeTruthy();
      expect(result.current.isError).toBe(true);
    });

    it('should not fetch when repoId is not provided', () => {
      const { result } = renderHook(() => useRepositoryConfiguration(''), {
        wrapper: createWrapper(),
      });

      expect(result.current.isLoading).toBe(false);
      expect(result.current.data).toBeUndefined();
      expect(result.current.error).toBeNull();
    });
  });

  describe('useUpdateGlobalConfiguration', () => {
    it('should update global configuration successfully', async () => {
      const { result } = renderHook(() => useUpdateGlobalConfiguration(), {
        wrapper: createWrapper(),
      });

      const updatedConfig = {
        ...mockGlobalConfiguration,
        ui: {
          ...mockGlobalConfiguration.ui,
          theme: 'dark' as const,
        },
      };

      result.current.mutate(updatedConfig);

      await waitFor(() => expect(result.current.isLoading).toBe(false));

      expect(result.current.data?.data).toEqual({
        success: true,
        message: 'Global configuration updated successfully',
      });
      expect(result.current.error).toBeNull();
      expect(result.current.isSuccess).toBe(true);
    });

    it('should handle update global configuration error', async () => {
      server.use(
        http.put('/api/configuration/global', () => {
          return HttpResponse.json({ error: 'Server error' }, { status: 500 });
        })
      );

      const { result } = renderHook(() => useUpdateGlobalConfiguration(), {
        wrapper: createWrapper(),
      });

      result.current.mutate(mockGlobalConfiguration);

      await waitFor(() => expect(result.current.isLoading).toBe(false));

      expect(result.current.data).toBeUndefined();
      expect(result.current.error).toBeTruthy();
      expect(result.current.isError).toBe(true);
    });
  });

  describe('useUpdateRepositoryConfiguration', () => {
    it('should update repository configuration successfully', async () => {
      const { result } = renderHook(() => useUpdateRepositoryConfiguration(), {
        wrapper: createWrapper(),
      });

      result.current.mutate({
        repoId: 'repo-1',
        config: mockRepositoryConfiguration,
      });

      await waitFor(() => expect(result.current.isLoading).toBe(false));

      expect(result.current.data?.data).toEqual({
        success: true,
        message: 'Repository repo-1 configuration updated successfully',
      });
      expect(result.current.error).toBeNull();
      expect(result.current.isSuccess).toBe(true);
    });

    it('should handle update repository configuration error', async () => {
      server.use(
        http.put('/api/configuration/repository/:repoId', () => {
          return HttpResponse.json({ error: 'Server error' }, { status: 500 });
        })
      );

      const { result } = renderHook(() => useUpdateRepositoryConfiguration(), {
        wrapper: createWrapper(),
      });

      result.current.mutate({
        repoId: 'repo-1',
        config: mockRepositoryConfiguration,
      });

      await waitFor(() => expect(result.current.isLoading).toBe(false));

      expect(result.current.data).toBeUndefined();
      expect(result.current.error).toBeTruthy();
      expect(result.current.isError).toBe(true);
    });
  });

  describe('useDeleteRepositoryConfiguration', () => {
    it('should delete repository configuration successfully', async () => {
      const { result } = renderHook(() => useDeleteRepositoryConfiguration(), {
        wrapper: createWrapper(),
      });

      result.current.mutate('repo-1');

      await waitFor(() => expect(result.current.isLoading).toBe(false));

      expect(result.current.data?.data).toEqual({
        success: true,
        message: 'Repository repo-1 configuration deleted successfully',
      });
      expect(result.current.error).toBeNull();
      expect(result.current.isSuccess).toBe(true);
    });

    it('should handle delete repository configuration error', async () => {
      server.use(
        http.delete('/api/configuration/repository/:repoId', () => {
          return HttpResponse.json({ error: 'Server error' }, { status: 500 });
        })
      );

      const { result } = renderHook(() => useDeleteRepositoryConfiguration(), {
        wrapper: createWrapper(),
      });

      result.current.mutate('repo-1');

      await waitFor(() => expect(result.current.isLoading).toBe(false));

      expect(result.current.data).toBeUndefined();
      expect(result.current.error).toBeTruthy();
      expect(result.current.isError).toBe(true);
    });
  });

  describe('useTestConfiguration', () => {
    it('should test configuration successfully', async () => {
      const { result } = renderHook(() => useTestConfiguration(), {
        wrapper: createWrapper(),
      });

      result.current.mutate(mockConfiguration);

      await waitFor(() => expect(result.current.isLoading).toBe(false));

      expect(result.current.data?.data).toEqual(mockTestResult);
      expect(result.current.error).toBeNull();
      expect(result.current.isSuccess).toBe(true);
    });

    it('should handle test configuration error', async () => {
      const { result } = renderHook(() => useTestConfiguration(), {
        wrapper: createWrapper(),
      });

      const invalidConfig = { ...mockConfiguration, version: undefined };

      result.current.mutate(invalidConfig as any);

      await waitFor(() => expect(result.current.isLoading).toBe(false));

      expect(result.current.data).toBeUndefined();
      expect(result.current.error).toBeTruthy();
      expect(result.current.isError).toBe(true);
    });
  });
});