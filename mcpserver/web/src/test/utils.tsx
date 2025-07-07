import React, { ReactElement } from 'react';
import { render, RenderOptions } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { vi } from 'vitest';

// Mock react-hot-toast
vi.mock('react-hot-toast', () => ({
  toast: {
    success: vi.fn(),
    error: vi.fn(),
    loading: vi.fn(),
    dismiss: vi.fn(),
  },
  Toaster: () => null,
}));

// Mock localStorage
Object.defineProperty(window, 'localStorage', {
  value: {
    getItem: vi.fn(),
    setItem: vi.fn(),
    removeItem: vi.fn(),
    clear: vi.fn(),
  },
  writable: true,
});

// Create a fresh QueryClient for each test
function createTestQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: {
        retry: false,
        cacheTime: 0,
      },
      mutations: {
        retry: false,
      },
    },
  });
}

// Custom render function that includes providers
interface CustomRenderOptions extends Omit<RenderOptions, 'wrapper'> {
  queryClient?: QueryClient;
}

function customRender(
  ui: ReactElement,
  options: CustomRenderOptions = {}
) {
  const { queryClient = createTestQueryClient(), ...renderOptions } = options;

  function Wrapper({ children }: { children: React.ReactNode }) {
    return (
      <QueryClientProvider client={queryClient}>
        {children}
      </QueryClientProvider>
    );
  }

  return {
    ...render(ui, { wrapper: Wrapper, ...renderOptions }),
    queryClient,
  };
}

// Test utilities for common scenarios
export function createMockUser(overrides = {}) {
  return {
    userId: 'test-user',
    email: 'test@example.com',
    name: 'Test User',
    roles: ['user'],
    status: 'active',
    createdAt: '2023-01-01T00:00:00Z',
    updatedAt: '2023-01-01T00:00:00Z',
    ...overrides,
  };
}

export function createMockRole(overrides = {}) {
  return {
    id: 'test-role',
    name: 'Test Role',
    description: 'Test role description',
    permissions: [],
    isSystem: false,
    createdAt: '2023-01-01T00:00:00Z',
    updatedAt: '2023-01-01T00:00:00Z',
    ...overrides,
  };
}

export function createMockConfiguration(overrides = {}) {
  return {
    version: '1.0.0',
    global: {
      mcpServers: {},
      ui: {
        theme: 'light' as const,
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
    },
    repositories: {},
    roles: {},
    users: {},
    teams: {},
    metadata: {
      createdAt: '2023-01-01T00:00:00Z',
      updatedAt: '2023-01-01T00:00:00Z',
      version: '1.0.0',
    },
    ...overrides,
  };
}

// Wait for loading states to complete
export async function waitForLoadingToFinish() {
  const { waitFor } = await import('@testing-library/react');
  await waitFor(() => {
    expect(document.querySelector('[data-testid="loading"]')).not.toBeInTheDocument();
  }, { timeout: 5000 });
}

// Common test data
export const TEST_CONFIG = {
  API_BASE_URL: '/api',
  TEST_TIMEOUT: 5000,
  DEFAULT_QUERY_TIMEOUT: 1000,
};

// Export everything from testing-library
export * from '@testing-library/react';
export { default as userEvent } from '@testing-library/user-event';
export { customRender as render };
export { createTestQueryClient };