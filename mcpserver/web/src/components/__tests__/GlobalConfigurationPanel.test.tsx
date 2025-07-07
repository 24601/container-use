import { describe, it, expect, vi } from 'vitest';
import { render, screen, waitFor, fireEvent } from '../../test/utils';
import GlobalConfigurationPanel from '../GlobalConfigurationPanel';
import { server } from '../../test/mocks/server';
import { http, HttpResponse } from 'msw';
import { mockGlobalConfiguration } from '../../test/mocks/data';

describe('GlobalConfigurationPanel', () => {
  it('should render loading state initially', async () => {
    // Delay the API response to test loading state
    server.use(
      http.get('/api/configuration/global', async () => {
        await new Promise(resolve => setTimeout(resolve, 100));
        return HttpResponse.json(mockGlobalConfiguration);
      })
    );

    render(<GlobalConfigurationPanel />);

    expect(screen.getByTestId('loading-spinner')).toBeInTheDocument();
  });

  it('should render global configuration form when data is loaded', async () => {
    render(<GlobalConfigurationPanel />);

    await waitFor(() => {
      expect(screen.queryByTestId('loading-spinner')).not.toBeInTheDocument();
    });

    // Check for main sections
    expect(screen.getByText('MCP Servers')).toBeInTheDocument();
    expect(screen.getByText('UI Preferences')).toBeInTheDocument();
    expect(screen.getByText('Security Settings')).toBeInTheDocument();
    expect(screen.getByText('Feature Flags')).toBeInTheDocument();
  });

  it('should display error message when configuration fails to load', async () => {
    server.use(
      http.get('/api/configuration/global', () => {
        return HttpResponse.json({ error: 'Server error' }, { status: 500 });
      })
    );

    render(<GlobalConfigurationPanel />);

    await waitFor(() => {
      expect(screen.getByText(/failed to load/i)).toBeInTheDocument();
    });
  });

  it('should display current configuration values', async () => {
    render(<GlobalConfigurationPanel />);

    await waitFor(() => {
      expect(screen.queryByTestId('loading-spinner')).not.toBeInTheDocument();
    });

    // Check UI preferences
    expect(screen.getByDisplayValue('light')).toBeInTheDocument();
    expect(screen.getByDisplayValue('en')).toBeInTheDocument();

    // Check security settings
    const requireAuthCheckbox = screen.getByRole('checkbox', { name: /require authentication/i });
    expect(requireAuthCheckbox).toBeChecked();

    const auditLoggingCheckbox = screen.getByRole('checkbox', { name: /audit logging/i });
    expect(auditLoggingCheckbox).toBeChecked();
  });

  it('should handle form submission successfully', async () => {
    render(<GlobalConfigurationPanel />);

    await waitFor(() => {
      expect(screen.queryByTestId('loading-spinner')).not.toBeInTheDocument();
    });

    // Change theme to dark
    const themeSelect = screen.getByLabelText(/theme/i);
    fireEvent.change(themeSelect, { target: { value: 'dark' } });

    // Submit form
    const saveButton = screen.getByText('Save Changes');
    fireEvent.click(saveButton);

    await waitFor(() => {
      expect(screen.getByText('Global configuration updated successfully')).toBeInTheDocument();
    });
  });

  it('should handle form validation errors', async () => {
    render(<GlobalConfigurationPanel />);

    await waitFor(() => {
      expect(screen.queryByTestId('loading-spinner')).not.toBeInTheDocument();
    });

    // Set invalid session timeout
    const sessionTimeoutInput = screen.getByLabelText(/session timeout/i);
    fireEvent.change(sessionTimeoutInput, { target: { value: '-1' } });

    // Submit form
    const saveButton = screen.getByText('Save Changes');
    fireEvent.click(saveButton);

    await waitFor(() => {
      expect(screen.getByText(/session timeout must be positive/i)).toBeInTheDocument();
    });
  });

  it('should handle server errors during form submission', async () => {
    server.use(
      http.put('/api/configuration/global', () => {
        return HttpResponse.json({ error: 'Server error' }, { status: 500 });
      })
    );

    render(<GlobalConfigurationPanel />);

    await waitFor(() => {
      expect(screen.queryByTestId('loading-spinner')).not.toBeInTheDocument();
    });

    // Submit form
    const saveButton = screen.getByText('Save Changes');
    fireEvent.click(saveButton);

    await waitFor(() => {
      expect(screen.getByText(/failed to update/i)).toBeInTheDocument();
    });
  });

  it('should reset form when reset button is clicked', async () => {
    render(<GlobalConfigurationPanel />);

    await waitFor(() => {
      expect(screen.queryByTestId('loading-spinner')).not.toBeInTheDocument();
    });

    // Change theme
    const themeSelect = screen.getByLabelText(/theme/i);
    fireEvent.change(themeSelect, { target: { value: 'dark' } });
    expect(themeSelect).toHaveValue('dark');

    // Reset form
    const resetButton = screen.getByText('Reset');
    fireEvent.click(resetButton);

    // Should revert to original value
    expect(themeSelect).toHaveValue('light');
  });

  it('should validate MCP server configuration', async () => {
    render(<GlobalConfigurationPanel />);

    await waitFor(() => {
      expect(screen.queryByTestId('loading-spinner')).not.toBeInTheDocument();
    });

    // Find MCP server section
    const mcpServerSection = screen.getByText('MCP Servers').closest('section');
    expect(mcpServerSection).toBeInTheDocument();

    // Check for container-use server
    expect(screen.getByText('container-use')).toBeInTheDocument();
    expect(screen.getByDisplayValue('/usr/local/bin/cu')).toBeInTheDocument();
    expect(screen.getByDisplayValue('120')).toBeInTheDocument();
  });

  it('should handle feature flag toggles', async () => {
    render(<GlobalConfigurationPanel />);

    await waitFor(() => {
      expect(screen.queryByTestId('loading-spinner')).not.toBeInTheDocument();
    });

    // Find feature flags section
    const teamSharingToggle = screen.getByRole('checkbox', { name: /team sharing/i });
    expect(teamSharingToggle).toBeChecked();

    // Toggle feature
    fireEvent.click(teamSharingToggle);
    expect(teamSharingToggle).not.toBeChecked();

    // Toggle back
    fireEvent.click(teamSharingToggle);
    expect(teamSharingToggle).toBeChecked();
  });

  it('should test configuration', async () => {
    render(<GlobalConfigurationPanel />);

    await waitFor(() => {
      expect(screen.queryByTestId('loading-spinner')).not.toBeInTheDocument();
    });

    // Find test button
    const testButton = screen.getByText('Test Configuration');
    fireEvent.click(testButton);

    await waitFor(() => {
      expect(screen.getByText('Configuration test passed')).toBeInTheDocument();
    });
  });

  it('should handle configuration test failure', async () => {
    server.use(
      http.post('/api/configuration/test', () => {
        return HttpResponse.json({
          success: false,
          message: 'Configuration test failed',
          errors: ['Invalid timeout value'],
        });
      })
    );

    render(<GlobalConfigurationPanel />);

    await waitFor(() => {
      expect(screen.queryByTestId('loading-spinner')).not.toBeInTheDocument();
    });

    // Test configuration
    const testButton = screen.getByText('Test Configuration');
    fireEvent.click(testButton);

    await waitFor(() => {
      expect(screen.getByText('Configuration test failed')).toBeInTheDocument();
    });
  });

  it('should have proper accessibility attributes', async () => {
    render(<GlobalConfigurationPanel />);

    await waitFor(() => {
      expect(screen.queryByTestId('loading-spinner')).not.toBeInTheDocument();
    });

    // Check form has proper labels
    const themeSelect = screen.getByLabelText(/theme/i);
    expect(themeSelect).toHaveAccessibleName();

    const sessionTimeoutInput = screen.getByLabelText(/session timeout/i);
    expect(sessionTimeoutInput).toHaveAccessibleName();

    // Check checkboxes have proper labels
    const requireAuthCheckbox = screen.getByRole('checkbox', { name: /require authentication/i });
    expect(requireAuthCheckbox).toHaveAccessibleName();
  });

  it('should handle keyboard navigation', async () => {
    render(<GlobalConfigurationPanel />);

    await waitFor(() => {
      expect(screen.queryByTestId('loading-spinner')).not.toBeInTheDocument();
    });

    // Test tab navigation
    const themeSelect = screen.getByLabelText(/theme/i);
    themeSelect.focus();
    expect(themeSelect).toHaveFocus();

    // Test enter key on save button
    const saveButton = screen.getByText('Save Changes');
    saveButton.focus();
    fireEvent.keyDown(saveButton, { key: 'Enter' });

    // Should trigger form submission
    await waitFor(() => {
      expect(screen.getByText('Global configuration updated successfully')).toBeInTheDocument();
    });
  });

  it('should display validation errors inline', async () => {
    render(<GlobalConfigurationPanel />);

    await waitFor(() => {
      expect(screen.queryByTestId('loading-spinner')).not.toBeInTheDocument();
    });

    // Enter invalid session timeout
    const sessionTimeoutInput = screen.getByLabelText(/session timeout/i);
    fireEvent.change(sessionTimeoutInput, { target: { value: 'invalid' } });
    fireEvent.blur(sessionTimeoutInput);

    // Should show validation error
    await waitFor(() => {
      expect(screen.getByText(/must be a number/i)).toBeInTheDocument();
    });
  });

  it('should handle auto-save functionality', async () => {
    render(<GlobalConfigurationPanel />);

    await waitFor(() => {
      expect(screen.queryByTestId('loading-spinner')).not.toBeInTheDocument();
    });

    // Check if auto-save is enabled
    const autoSaveCheckbox = screen.getByRole('checkbox', { name: /auto save/i });
    expect(autoSaveCheckbox).toBeChecked();

    // Change a value with auto-save enabled
    const languageSelect = screen.getByLabelText(/language/i);
    fireEvent.change(languageSelect, { target: { value: 'es' } });

    // Should auto-save after delay
    await waitFor(() => {
      expect(screen.getByText('Auto-saved')).toBeInTheDocument();
    }, { timeout: 2000 });
  });
});