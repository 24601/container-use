import { describe, it, expect, vi } from 'vitest';
import { render, screen, waitFor, fireEvent } from '../../test/utils';
import ConfigurationDashboard from '../ConfigurationDashboard';
import { server } from '../../test/mocks/server';
import { http, HttpResponse } from 'msw';

// Mock the child components to focus on the dashboard logic
vi.mock('../GlobalConfigurationPanel', () => ({
  default: () => <div data-testid="global-config-panel">Global Configuration Panel</div>,
}));

vi.mock('../RepositoryConfigurationPanel', () => ({
  default: () => <div data-testid="repository-config-panel">Repository Configuration Panel</div>,
}));

vi.mock('../PermissionManager', () => ({
  default: () => <div data-testid="permission-manager">Permission Manager</div>,
}));

vi.mock('../AuditLogViewer', () => ({
  default: () => <div data-testid="audit-log-viewer">Audit Log Viewer</div>,
}));

describe('ConfigurationDashboard', () => {
  it('should render loading state initially', async () => {
    // Delay the API response to test loading state
    server.use(
      http.get('/api/configuration', async () => {
        await new Promise(resolve => setTimeout(resolve, 100));
        return HttpResponse.json({});
      })
    );

    render(<ConfigurationDashboard />);

    expect(screen.getByTestId('loading-spinner')).toBeInTheDocument();
  });

  it('should render configuration dashboard when data is loaded', async () => {
    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.queryByTestId('loading-spinner')).not.toBeInTheDocument();
    });

    // Check that the main dashboard elements are present
    expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    expect(screen.getByText('Global')).toBeInTheDocument();
    expect(screen.getByText('Repositories')).toBeInTheDocument();
    expect(screen.getByText('Permissions')).toBeInTheDocument();
    expect(screen.getByText('Audit Log')).toBeInTheDocument();
  });

  it('should display error message when configuration fails to load', async () => {
    server.use(
      http.get('/api/configuration', () => {
        return HttpResponse.json(
          {
            type: 'configuration_error',
            message: 'Failed to load configuration',
            details: { reason: 'Database connection failed' },
            suggestions: ['Check database connection', 'Restart the service'],
          },
          { status: 500 }
        );
      })
    );

    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('Failed to load configuration')).toBeInTheDocument();
    });

    // Check that suggestions are displayed
    expect(screen.getByText('Check database connection')).toBeInTheDocument();
    expect(screen.getByText('Restart the service')).toBeInTheDocument();

    // Check that retry button is present
    expect(screen.getByText('Retry')).toBeInTheDocument();
  });

  it('should handle retry functionality', async () => {
    let callCount = 0;
    server.use(
      http.get('/api/configuration', () => {
        callCount++;
        if (callCount === 1) {
          return HttpResponse.json({ error: 'Server error' }, { status: 500 });
        }
        return HttpResponse.json({
          version: '1.0.0',
          global: {},
          repositories: {},
          roles: {},
          users: {},
          metadata: {},
        });
      })
    );

    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('Failed to load configuration')).toBeInTheDocument();
    });

    // Click retry button
    fireEvent.click(screen.getByText('Retry'));

    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    expect(callCount).toBe(2);
  });

  it('should switch between tabs correctly', async () => {
    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    // Initially, Global tab should be active
    expect(screen.getByTestId('global-config-panel')).toBeInTheDocument();

    // Click on Repositories tab
    fireEvent.click(screen.getByText('Repositories'));
    expect(screen.getByTestId('repository-config-panel')).toBeInTheDocument();

    // Click on Permissions tab
    fireEvent.click(screen.getByText('Permissions'));
    expect(screen.getByTestId('permission-manager')).toBeInTheDocument();

    // Click on Audit Log tab
    fireEvent.click(screen.getByText('Audit Log'));
    expect(screen.getByTestId('audit-log-viewer')).toBeInTheDocument();
  });

  it('should show configuration status correctly', async () => {
    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    // Check for status indicators
    expect(screen.getByText('Last Updated:')).toBeInTheDocument();
    expect(screen.getByText('Version:')).toBeInTheDocument();
  });

  it('should handle empty configuration data', async () => {
    server.use(
      http.get('/api/configuration', () => {
        return HttpResponse.json(null);
      })
    );

    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('No configuration data available')).toBeInTheDocument();
    });
  });

  it('should display import/export buttons', async () => {
    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    // Check for import/export functionality
    expect(screen.getByLabelText('Import configuration')).toBeInTheDocument();
    expect(screen.getByLabelText('Export configuration')).toBeInTheDocument();
  });

  it('should handle keyboard navigation', async () => {
    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    const globalTab = screen.getByText('Global');
    const repositoriesTab = screen.getByText('Repositories');

    // Focus on the first tab
    globalTab.focus();
    expect(globalTab).toHaveFocus();

    // Navigate with keyboard
    fireEvent.keyDown(globalTab, { key: 'ArrowRight' });
    expect(repositoriesTab).toHaveFocus();

    // Activate with Enter
    fireEvent.keyDown(repositoriesTab, { key: 'Enter' });
    expect(screen.getByTestId('repository-config-panel')).toBeInTheDocument();
  });

  it('should display skip navigation link', async () => {
    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    // Check for skip navigation link
    const skipLink = screen.getByText('Skip to main content');
    expect(skipLink).toBeInTheDocument();
    expect(skipLink).toHaveClass('sr-only');
  });

  it('should have proper ARIA labels and accessibility attributes', async () => {
    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    // Check main content landmark
    expect(screen.getByRole('main')).toBeInTheDocument();

    // Check tab list accessibility
    const tabList = screen.getByRole('tablist');
    expect(tabList).toHaveAttribute('aria-label', 'Configuration sections');

    // Check individual tabs
    const globalTab = screen.getByRole('tab', { name: /global/i });
    expect(globalTab).toHaveAttribute('aria-controls');
    expect(globalTab).toHaveAttribute('aria-selected');

    // Check tab panels
    const tabPanels = screen.getAllByRole('tabpanel');
    expect(tabPanels.length).toBeGreaterThan(0);
    tabPanels.forEach(panel => {
      expect(panel).toHaveAttribute('aria-labelledby');
    });
  });

  it('should handle window resize and responsive behavior', async () => {
    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    // Simulate mobile viewport
    Object.defineProperty(window, 'innerWidth', {
      writable: true,
      configurable: true,
      value: 768,
    });

    fireEvent(window, new Event('resize'));

    // Dashboard should still be functional on mobile
    expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    expect(screen.getByText('Global')).toBeInTheDocument();
  });
});