import { test, expect } from '@playwright/test';

test.describe('Configuration Management E2E', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to the configuration dashboard
    await page.goto('/');
    
    // Wait for the dashboard to load
    await expect(page.getByText('Configuration Management')).toBeVisible();
  });

  test('should load configuration dashboard', async ({ page }) => {
    // Check main elements are present
    await expect(page.getByText('Configuration Management')).toBeVisible();
    await expect(page.getByText('Global')).toBeVisible();
    await expect(page.getByText('Repositories')).toBeVisible();
    await expect(page.getByText('Permissions')).toBeVisible();
    await expect(page.getByText('Audit Log')).toBeVisible();
  });

  test('should navigate between tabs', async ({ page }) => {
    // Initially on Global tab
    await expect(page.getByText('MCP Servers')).toBeVisible();

    // Click Repositories tab
    await page.getByText('Repositories').click();
    await expect(page.getByText('Repository Configuration')).toBeVisible();

    // Click Permissions tab
    await page.getByText('Permissions').click();
    await expect(page.getByText('Permission Manager')).toBeVisible();

    // Click Audit Log tab
    await page.getByText('Audit Log').click();
    await expect(page.getByText('Audit Log')).toBeVisible();
  });

  test('should update global configuration', async ({ page }) => {
    // Change theme from light to dark
    const themeSelect = page.getByLabel('Theme');
    await themeSelect.selectOption('dark');

    // Save changes
    await page.getByText('Save Changes').click();

    // Check for success message
    await expect(page.getByText('Global configuration updated successfully')).toBeVisible();

    // Verify the change persisted
    await page.reload();
    await expect(page.getByText('Configuration Management')).toBeVisible();
    await expect(themeSelect).toHaveValue('dark');
  });

  test('should handle form validation', async ({ page }) => {
    // Enter invalid session timeout
    const sessionTimeoutInput = page.getByLabel('Session Timeout');
    await sessionTimeoutInput.fill('-1');

    // Try to save
    await page.getByText('Save Changes').click();

    // Should show validation error
    await expect(page.getByText(/must be positive/i)).toBeVisible();

    // Fix the error
    await sessionTimeoutInput.fill('3600');

    // Save should work now
    await page.getByText('Save Changes').click();
    await expect(page.getByText('Global configuration updated successfully')).toBeVisible();
  });

  test('should test configuration', async ({ page }) => {
    // Click test button
    await page.getByText('Test Configuration').click();

    // Should show test result
    await expect(page.getByText('Configuration test passed')).toBeVisible();
  });

  test('should manage repository configurations', async ({ page }) => {
    // Navigate to repositories tab
    await page.getByText('Repositories').click();
    await expect(page.getByText('Repository Configuration')).toBeVisible();

    // Add new repository
    await page.getByText('Add Repository').click();

    // Fill repository details
    await page.getByLabel('Repository ID').fill('test-repo');
    await page.getByLabel('Max Environments').fill('5');

    // Save repository
    await page.getByText('Save Repository').click();

    // Check for success message
    await expect(page.getByText('Repository test-repo configuration updated successfully')).toBeVisible();
  });

  test('should manage user permissions', async ({ page }) => {
    // Navigate to permissions tab
    await page.getByText('Permissions').click();
    await expect(page.getByText('Permission Manager')).toBeVisible();

    // Add new user
    await page.getByText('Add User').click();

    // Fill user details
    await page.getByLabel('Email').fill('test@example.com');
    await page.getByLabel('Name').fill('Test User');
    await page.getByLabel('Role').selectOption('user');

    // Save user
    await page.getByText('Save User').click();

    // Check for success message
    await expect(page.getByText('User created successfully')).toBeVisible();
  });

  test('should view audit log', async ({ page }) => {
    // Navigate to audit log tab
    await page.getByText('Audit Log').click();
    await expect(page.getByText('Audit Log')).toBeVisible();

    // Check for audit entries
    await expect(page.getByText('configuration.update')).toBeVisible();
    await expect(page.getByText('user.login')).toBeVisible();

    // Test filtering
    await page.getByLabel('Filter by action').selectOption('configuration.update');
    await page.getByText('Apply Filter').click();

    // Should only show configuration updates
    await expect(page.getByText('configuration.update')).toBeVisible();
    await expect(page.getByText('user.login')).not.toBeVisible();
  });

  test('should export configuration', async ({ page }) => {
    // Click export button
    const [download] = await Promise.all([
      page.waitForEvent('download'),
      page.getByLabelText('Export configuration').click()
    ]);

    // Check download
    expect(download.suggestedFilename()).toBe('configuration.json');
    
    // Check success message
    await expect(page.getByText('Configuration exported successfully')).toBeVisible();
  });

  test('should import configuration', async ({ page }) => {
    // Create a test file
    const testConfig = JSON.stringify({
      version: '1.0.0',
      global: {
        ui: { theme: 'dark' }
      }
    });

    // Upload file
    const fileInput = page.getByLabel('Import file');
    await fileInput.setInputFiles({
      name: 'config.json',
      mimeType: 'application/json',
      buffer: Buffer.from(testConfig)
    });

    // Check success message
    await expect(page.getByText('Configuration imported successfully')).toBeVisible();
  });

  test('should handle errors gracefully', async ({ page }) => {
    // Mock server error
    await page.route('/api/configuration/global', route => {
      route.fulfill({ status: 500, body: JSON.stringify({ error: 'Server error' }) });
    });

    // Try to save
    await page.getByText('Save Changes').click();

    // Should show error message
    await expect(page.getByText('Failed to update global configuration')).toBeVisible();
  });

  test('should support keyboard navigation', async ({ page }) => {
    // Test tab navigation
    await page.keyboard.press('Tab');
    await expect(page.getByText('Global')).toBeFocused();

    // Navigate with arrow keys
    await page.keyboard.press('ArrowRight');
    await expect(page.getByText('Repositories')).toBeFocused();

    // Activate with Enter
    await page.keyboard.press('Enter');
    await expect(page.getByText('Repository Configuration')).toBeVisible();
  });

  test('should be responsive on mobile', async ({ page }) => {
    // Set mobile viewport
    await page.setViewportSize({ width: 375, height: 667 });

    // Dashboard should still be functional
    await expect(page.getByText('Configuration Management')).toBeVisible();
    await expect(page.getByText('Global')).toBeVisible();

    // Tabs should be accessible
    await page.getByText('Repositories').click();
    await expect(page.getByText('Repository Configuration')).toBeVisible();
  });

  test('should handle concurrent users', async ({ page, context }) => {
    // Open second tab to simulate another user
    const page2 = await context.newPage();
    await page2.goto('/');
    await expect(page2.getByText('Configuration Management')).toBeVisible();

    // User 1 changes theme
    const themeSelect1 = page.getByLabel('Theme');
    await themeSelect1.selectOption('dark');

    // User 2 also changes theme
    const themeSelect2 = page2.getByLabel('Theme');
    await themeSelect2.selectOption('auto');

    // User 1 saves first
    await page.getByText('Save Changes').click();
    await expect(page.getByText('Global configuration updated successfully')).toBeVisible();

    // User 2 tries to save
    await page2.getByText('Save Changes').click();

    // Should show conflict message
    await expect(page2.getByText('Configuration was modified by another user')).toBeVisible();
  });

  test('should auto-save when enabled', async ({ page }) => {
    // Enable auto-save
    const autoSaveCheckbox = page.getByLabel('Auto Save');
    await autoSaveCheckbox.check();

    // Make a change
    const languageSelect = page.getByLabel('Language');
    await languageSelect.selectOption('es');

    // Should auto-save after delay
    await expect(page.getByText('Auto-saved')).toBeVisible({ timeout: 5000 });
  });

  test('should maintain state during navigation', async ({ page }) => {
    // Make changes to global config
    const themeSelect = page.getByLabel('Theme');
    await themeSelect.selectOption('dark');

    // Navigate to repositories
    await page.getByText('Repositories').click();
    await expect(page.getByText('Repository Configuration')).toBeVisible();

    // Navigate back to global
    await page.getByText('Global').click();

    // Changes should be preserved
    await expect(themeSelect).toHaveValue('dark');
  });
});