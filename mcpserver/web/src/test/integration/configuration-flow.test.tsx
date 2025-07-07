import { describe, it, expect, vi } from 'vitest';
import { render, screen, waitFor, fireEvent } from '../utils';
import { server } from '../mocks/server';
import { http, HttpResponse } from 'msw';
import ConfigurationDashboard from '../../components/ConfigurationDashboard';
import { mockConfiguration, mockGlobalConfiguration } from '../mocks/data';

describe('Configuration Management Integration', () => {
  it('should complete full configuration workflow', async () => {
    render(<ConfigurationDashboard />);

    // Wait for initial load
    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    // Step 1: View global configuration
    expect(screen.getByText('Global')).toBeInTheDocument();
    expect(screen.getByDisplayValue('light')).toBeInTheDocument();

    // Step 2: Modify global configuration
    const themeSelect = screen.getByLabelText(/theme/i);
    fireEvent.change(themeSelect, { target: { value: 'dark' } });

    // Step 3: Save configuration
    const saveButton = screen.getByText('Save Changes');
    fireEvent.click(saveButton);

    await waitFor(() => {
      expect(screen.getByText('Global configuration updated successfully')).toBeInTheDocument();
    });

    // Step 4: Switch to repository configuration
    fireEvent.click(screen.getByText('Repositories'));

    await waitFor(() => {
      expect(screen.getByText('Repository Configuration')).toBeInTheDocument();
    });

    // Step 5: Add new repository configuration
    const addRepoButton = screen.getByText('Add Repository');
    fireEvent.click(addRepoButton);

    const repoIdInput = screen.getByLabelText(/repository id/i);
    fireEvent.change(repoIdInput, { target: { value: 'new-repo' } });

    const saveRepoButton = screen.getByText('Save Repository');
    fireEvent.click(saveRepoButton);

    await waitFor(() => {
      expect(screen.getByText('Repository new-repo configuration updated successfully')).toBeInTheDocument();
    });

    // Step 6: View audit log
    fireEvent.click(screen.getByText('Audit Log'));

    await waitFor(() => {
      expect(screen.getByText('Audit Log')).toBeInTheDocument();
    });

    // Should show configuration changes in audit log
    expect(screen.getByText('configuration.update')).toBeInTheDocument();
  });

  it('should handle error recovery gracefully', async () => {
    // First request fails
    let requestCount = 0;
    server.use(
      http.get('/api/configuration', () => {
        requestCount++;
        if (requestCount === 1) {
          return HttpResponse.json({ error: 'Server error' }, { status: 500 });
        }
        return HttpResponse.json(mockConfiguration);
      })
    );

    render(<ConfigurationDashboard />);

    // Should show error initially
    await waitFor(() => {
      expect(screen.getByText('Failed to load configuration')).toBeInTheDocument();
    });

    // Retry should work
    fireEvent.click(screen.getByText('Retry'));

    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    expect(requestCount).toBe(2);
  });

  it('should validate configuration before saving', async () => {
    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    // Enter invalid configuration
    const sessionTimeoutInput = screen.getByLabelText(/session timeout/i);
    fireEvent.change(sessionTimeoutInput, { target: { value: '-1' } });

    // Try to save
    const saveButton = screen.getByText('Save Changes');
    fireEvent.click(saveButton);

    // Should show validation error
    await waitFor(() => {
      expect(screen.getByText(/must be positive/i)).toBeInTheDocument();
    });

    // Fix the error
    fireEvent.change(sessionTimeoutInput, { target: { value: '3600' } });

    // Save should work now
    fireEvent.click(saveButton);

    await waitFor(() => {
      expect(screen.getByText('Global configuration updated successfully')).toBeInTheDocument();
    });
  });

  it('should handle concurrent users and conflicts', async () => {
    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    // Simulate concurrent modification
    server.use(
      http.put('/api/configuration/global', () => {
        return HttpResponse.json({
          error: 'Configuration was modified by another user',
          type: 'conflict_error',
          suggestions: ['Refresh the page to get the latest version'],
        }, { status: 409 });
      })
    );

    // Try to save
    const saveButton = screen.getByText('Save Changes');
    fireEvent.click(saveButton);

    await waitFor(() => {
      expect(screen.getByText('Configuration was modified by another user')).toBeInTheDocument();
      expect(screen.getByText('Refresh the page to get the latest version')).toBeInTheDocument();
    });
  });

  it('should support keyboard navigation throughout the interface', async () => {
    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    // Test tab navigation
    const globalTab = screen.getByText('Global');
    globalTab.focus();
    expect(globalTab).toHaveFocus();

    // Navigate to next tab
    fireEvent.keyDown(globalTab, { key: 'ArrowRight' });
    const repositoriesTab = screen.getByText('Repositories');
    expect(repositoriesTab).toHaveFocus();

    // Activate tab
    fireEvent.keyDown(repositoriesTab, { key: 'Enter' });
    expect(screen.getByText('Repository Configuration')).toBeInTheDocument();

    // Navigate within form
    const firstInput = screen.getAllByRole('textbox')[0];
    firstInput.focus();
    expect(firstInput).toHaveFocus();

    // Tab to next field
    fireEvent.keyDown(firstInput, { key: 'Tab' });
    const nextElement = document.activeElement;
    expect(nextElement).not.toBe(firstInput);
  });

  it('should handle bulk operations', async () => {
    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    // Go to repositories tab
    fireEvent.click(screen.getByText('Repositories'));

    await waitFor(() => {
      expect(screen.getByText('Repository Configuration')).toBeInTheDocument();
    });

    // Select multiple repositories
    const selectAllCheckbox = screen.getByLabelText(/select all/i);
    fireEvent.click(selectAllCheckbox);

    // Bulk delete
    const bulkDeleteButton = screen.getByText('Delete Selected');
    fireEvent.click(bulkDeleteButton);

    // Confirm deletion
    const confirmButton = screen.getByText('Confirm Delete');
    fireEvent.click(confirmButton);

    await waitFor(() => {
      expect(screen.getByText('Selected repositories deleted successfully')).toBeInTheDocument();
    });
  });

  it('should support import/export functionality', async () => {
    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    // Test export
    const exportButton = screen.getByLabelText('Export configuration');
    fireEvent.click(exportButton);

    // Should trigger download
    await waitFor(() => {
      expect(screen.getByText('Configuration exported successfully')).toBeInTheDocument();
    });

    // Test import
    const importButton = screen.getByLabelText('Import configuration');
    const fileInput = screen.getByLabelText(/import file/i);

    const file = new File(['{"version": "1.0.0"}'], 'config.json', {
      type: 'application/json',
    });

    fireEvent.change(fileInput, { target: { files: [file] } });

    await waitFor(() => {
      expect(screen.getByText('Configuration imported successfully')).toBeInTheDocument();
    });
  });

  it('should handle real-time updates', async () => {
    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    // Simulate real-time update from server
    server.use(
      http.get('/api/configuration/global', () => {
        return HttpResponse.json({
          ...mockGlobalConfiguration,
          ui: {
            ...mockGlobalConfiguration.ui,
            theme: 'dark',
          },
        });
      })
    );

    // Trigger refetch (simulating real-time update)
    const refetchButton = screen.getByText('Refresh');
    fireEvent.click(refetchButton);

    await waitFor(() => {
      expect(screen.getByDisplayValue('dark')).toBeInTheDocument();
    });

    // Should show notification about update
    expect(screen.getByText('Configuration updated by another user')).toBeInTheDocument();
  });

  it('should handle offline scenarios', async () => {
    render(<ConfigurationDashboard />);

    await waitFor(() => {
      expect(screen.getByText('Configuration Management')).toBeInTheDocument();
    });

    // Simulate network failure
    server.use(
      http.put('/api/configuration/global', () => {
        return HttpResponse.error();
      })
    );

    // Try to save
    const saveButton = screen.getByText('Save Changes');
    fireEvent.click(saveButton);

    await waitFor(() => {
      expect(screen.getByText('Network error - changes saved locally')).toBeInTheDocument();
    });

    // Should show offline indicator
    expect(screen.getByText('Offline')).toBeInTheDocument();

    // Simulate network recovery
    server.use(
      http.put('/api/configuration/global', () => {
        return HttpResponse.json({ success: true });
      })
    );

    // Should auto-sync when back online
    await waitFor(() => {
      expect(screen.getByText('Back online - syncing changes')).toBeInTheDocument();
    });
  });
});