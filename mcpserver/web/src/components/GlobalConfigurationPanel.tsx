import React, { useState } from 'react';
import { useForm, Controller } from 'react-hook-form';
import { yupResolver } from '@hookform/resolvers/yup';
import * as yup from 'yup';
import {
  CheckCircleIcon,
  ExclamationCircleIcon,
  PlayIcon,
  PencilIcon,
  CheckIcon,
  XMarkIcon,
} from '@heroicons/react/24/outline';
import clsx from 'clsx';
import { GlobalConfiguration } from '../types/configuration';
import { useUpdateGlobalConfiguration, useTestConfiguration } from '../hooks/useConfiguration';
import LoadingSpinner from './LoadingSpinner';

interface GlobalConfigurationPanelProps {
  configuration: GlobalConfiguration;
}

const globalConfigSchema = yup.object().shape({
  mcpServers: yup.object().shape({
    'container-use': yup.object().shape({
      command: yup.string().required('Command is required'),
      args: yup.array().of(yup.string()),
      allowlist: yup.array().of(yup.string()).min(1, 'At least one allowlist item is required'),
      timeout: yup.number().positive('Timeout must be positive').required('Timeout is required'),
      enabled: yup.boolean(),
    }),
  }),
  ui: yup.object().shape({
    theme: yup.string().oneOf(['light', 'dark', 'auto']),
    language: yup.string(),
    notifications: yup.boolean(),
    autoSave: yup.boolean(),
    saveDelay: yup.number().positive(),
  }),
  security: yup.object().shape({
    requireAuth: yup.boolean(),
    sessionTimeout: yup.number().positive(),
    maxConcurrentUsers: yup.number().positive(),
    allowedOrigins: yup.array().of(yup.string()),
    rateLimiting: yup.boolean(),
    auditLogging: yup.boolean(),
  }),
  features: yup.object().shape({
    teamSharing: yup.boolean(),
    advancedEditor: yup.boolean(),
    realTimeUpdates: yup.boolean(),
    configurationImport: yup.boolean(),
    configurationExport: yup.boolean(),
  }),
});

const GlobalConfigurationPanel: React.FC<GlobalConfigurationPanelProps> = ({ configuration }) => {
  const [isEditing, setIsEditing] = useState(false);
  const [expandedSections, setExpandedSections] = useState<Set<string>>(new Set(['mcp-servers']));

  const updateConfiguration = useUpdateGlobalConfiguration();
  const testConfiguration = useTestConfiguration();

  const {
    control,
    handleSubmit,
    reset,
    formState: { errors, isDirty },
    watch,
  } = useForm<GlobalConfiguration>({
    resolver: yupResolver(globalConfigSchema) as any,
    defaultValues: configuration,
  });

  const handleEdit = () => {
    setIsEditing(true);
    reset(configuration);
  };

  const handleCancel = () => {
    setIsEditing(false);
    reset(configuration);
  };

  const handleSave = async (data: GlobalConfiguration) => {
    try {
      await updateConfiguration.mutateAsync(data);
      setIsEditing(false);
    } catch (error) {
      // Error is handled by the hook
    }
  };

  const handleTest = async () => {
    const currentData = watch();
    const testConfig = {
      version: '1.0.0',
      global: currentData,
      repositories: {},
      roles: {},
      users: {},
      metadata: {
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString(),
        version: '1.0.0',
      },
    };

    await testConfiguration.mutateAsync(testConfig);
  };

  const toggleSection = (section: string) => {
    const newExpanded = new Set(expandedSections);
    if (newExpanded.has(section)) {
      newExpanded.delete(section);
    } else {
      newExpanded.add(section);
    }
    setExpandedSections(newExpanded);
  };

  const mcpServer = configuration.mcpServers['container-use'];

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <h2 className="text-xl font-semibold text-gray-900">Global Configuration</h2>
        <div className="flex space-x-3">
          <button
            type="button"
            onClick={handleTest}
            disabled={testConfiguration.isLoading}
            className="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {testConfiguration.isLoading ? (
              <LoadingSpinner className="h-4 w-4 mr-2" />
            ) : (
              <PlayIcon className="h-4 w-4 mr-2" />
            )}
            Test
          </button>
          {!isEditing ? (
            <button
              type="button"
              onClick={handleEdit}
              className="inline-flex items-center px-3 py-2 border border-transparent text-sm leading-4 font-medium rounded-md text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
            >
              <PencilIcon className="h-4 w-4 mr-2" />
              Edit
            </button>
          ) : (
            <div className="flex space-x-2">
              <button
                type="button"
                onClick={handleCancel}
                className="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
              >
                <XMarkIcon className="h-4 w-4 mr-2" />
                Cancel
              </button>
              <button
                type="button"
                onClick={handleSubmit((data) => handleSave(data as GlobalConfiguration))}
                disabled={!isDirty || updateConfiguration.isLoading}
                className="inline-flex items-center px-3 py-2 border border-transparent text-sm leading-4 font-medium rounded-md text-white bg-green-600 hover:bg-green-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-green-500 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                {updateConfiguration.isLoading ? (
                  <LoadingSpinner className="h-4 w-4 mr-2" />
                ) : (
                  <CheckIcon className="h-4 w-4 mr-2" />
                )}
                Save
              </button>
            </div>
          )}
        </div>
      </div>

      <form onSubmit={handleSubmit((data) => handleSave(data as GlobalConfiguration))} className="space-y-6">
        {/* MCP Servers Section */}
        <div className="bg-white border border-gray-200 rounded-lg">
          <button
            type="button"
            onClick={() => toggleSection('mcp-servers')}
            className="w-full px-6 py-4 text-left flex items-center justify-between hover:bg-gray-50"
          >
            <h3 className="text-lg font-medium text-gray-900">Container Use MCP Server</h3>
            <div className="flex items-center space-x-3">
              {mcpServer.enabled ? (
                <div className="flex items-center text-green-600">
                  <CheckCircleIcon className="h-5 w-5 mr-1" />
                  <span className="text-sm font-medium">Active</span>
                </div>
              ) : (
                <div className="flex items-center text-gray-400">
                  <ExclamationCircleIcon className="h-5 w-5 mr-1" />
                  <span className="text-sm font-medium">Inactive</span>
                </div>
              )}
              <span className={clsx(
                'transform transition-transform duration-200',
                expandedSections.has('mcp-servers') ? 'rotate-90' : ''
              )}>
                ▶
              </span>
            </div>
          </button>

          {expandedSections.has('mcp-servers') && (
            <div className="px-6 pb-6 border-t border-gray-200">
              <div className="grid grid-cols-1 gap-6 mt-6">
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Command
                    </label>
                    {isEditing ? (
                      <Controller
                        name="mcpServers.container-use.command"
                        control={control}
                        render={({ field }) => (
                          <input
                            {...field}
                            type="text"
                            className={clsx(
                              'block w-full border-gray-300 rounded-md shadow-sm focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm',
                              errors.mcpServers?.['container-use']?.command && 'border-red-300'
                            )}
                          />
                        )}
                      />
                    ) : (
                      <div className="text-sm text-gray-900 bg-gray-50 px-3 py-2 rounded-md">
                        {mcpServer.command}
                      </div>
                    )}
                    {errors.mcpServers?.['container-use']?.command && (
                      <p className="mt-2 text-sm text-red-600">
                        {errors.mcpServers['container-use'].command.message}
                      </p>
                    )}
                  </div>

                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-2">
                      Timeout (seconds)
                    </label>
                    {isEditing ? (
                      <Controller
                        name="mcpServers.container-use.timeout"
                        control={control}
                        render={({ field }) => (
                          <input
                            {...field}
                            type="number"
                            min="1"
                            className={clsx(
                              'block w-full border-gray-300 rounded-md shadow-sm focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm',
                              errors.mcpServers?.['container-use']?.timeout && 'border-red-300'
                            )}
                          />
                        )}
                      />
                    ) : (
                      <div className="text-sm text-gray-900 bg-gray-50 px-3 py-2 rounded-md">
                        {mcpServer.timeout}s
                      </div>
                    )}
                    {errors.mcpServers?.['container-use']?.timeout && (
                      <p className="mt-2 text-sm text-red-600">
                        {errors.mcpServers['container-use'].timeout.message}
                      </p>
                    )}
                  </div>
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Allowlist
                  </label>
                  {isEditing ? (
                    <Controller
                      name="mcpServers.container-use.allowlist"
                      control={control}
                      render={({ field }) => (
                        <textarea
                          {...field}
                          value={field.value?.join(', ') || ''}
                          onChange={(e) => field.onChange(e.target.value.split(',').map(s => s.trim()).filter(Boolean))}
                          rows={3}
                          className={clsx(
                            'block w-full border-gray-300 rounded-md shadow-sm focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm',
                            errors.mcpServers?.['container-use']?.allowlist && 'border-red-300'
                          )}
                          placeholder="environment_*, list_*, inspect_*"
                        />
                      )}
                    />
                  ) : (
                    <div className="text-sm text-gray-900 bg-gray-50 px-3 py-2 rounded-md">
                      {mcpServer.allowlist.join(', ')}
                    </div>
                  )}
                  {errors.mcpServers?.['container-use']?.allowlist && (
                    <p className="mt-2 text-sm text-red-600">
                      {errors.mcpServers['container-use'].allowlist.message}
                    </p>
                  )}
                </div>

                <div>
                  <div className="flex items-center">
                    {isEditing ? (
                      <Controller
                        name="mcpServers.container-use.enabled"
                        control={control}
                        render={({ field }) => (
                          <input
                            name={field.name}
                            ref={field.ref}
                            onBlur={field.onBlur}
                            onChange={field.onChange}
                            type="checkbox"
                            checked={field.value}
                            className="h-4 w-4 text-indigo-600 focus:ring-indigo-500 border-gray-300 rounded"
                          />
                        )}
                      />
                    ) : (
                      <input
                        type="checkbox"
                        checked={mcpServer.enabled}
                        disabled
                        className="h-4 w-4 text-indigo-600 border-gray-300 rounded opacity-50"
                      />
                    )}
                    <label className="ml-2 block text-sm text-gray-900">
                      Server Enabled
                    </label>
                  </div>
                </div>
              </div>
            </div>
          )}
        </div>

        {/* UI Preferences Section */}
        <div className="bg-white border border-gray-200 rounded-lg">
          <button
            type="button"
            onClick={() => toggleSection('ui-preferences')}
            className="w-full px-6 py-4 text-left flex items-center justify-between hover:bg-gray-50"
          >
            <h3 className="text-lg font-medium text-gray-900">UI Preferences</h3>
            <span className={clsx(
              'transform transition-transform duration-200',
              expandedSections.has('ui-preferences') ? 'rotate-90' : ''
            )}>
              ▶
            </span>
          </button>

          {expandedSections.has('ui-preferences') && (
            <div className="px-6 pb-6 border-t border-gray-200">
              <div className="grid grid-cols-2 gap-6 mt-6">
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Theme
                  </label>
                  {isEditing ? (
                    <Controller
                      name="ui.theme"
                      control={control}
                      render={({ field }) => (
                        <select
                          {...field}
                          className="block w-full border-gray-300 rounded-md shadow-sm focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm"
                        >
                          <option value="auto">Auto</option>
                          <option value="light">Light</option>
                          <option value="dark">Dark</option>
                        </select>
                      )}
                    />
                  ) : (
                    <div className="text-sm text-gray-900 bg-gray-50 px-3 py-2 rounded-md capitalize">
                      {configuration.ui.theme}
                    </div>
                  )}
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Language
                  </label>
                  {isEditing ? (
                    <Controller
                      name="ui.language"
                      control={control}
                      render={({ field }) => (
                        <input
                          {...field}
                          type="text"
                          className="block w-full border-gray-300 rounded-md shadow-sm focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm"
                        />
                      )}
                    />
                  ) : (
                    <div className="text-sm text-gray-900 bg-gray-50 px-3 py-2 rounded-md">
                      {configuration.ui.language}
                    </div>
                  )}
                </div>
              </div>

              <div className="mt-6 space-y-4">
                <div className="flex items-center">
                  {isEditing ? (
                    <Controller
                      name="ui.notifications"
                      control={control}
                      render={({ field }) => (
                        <input
                          name={field.name}
                          ref={field.ref}
                          onBlur={field.onBlur}
                          onChange={field.onChange}
                          type="checkbox"
                          checked={field.value}
                          className="h-4 w-4 text-indigo-600 focus:ring-indigo-500 border-gray-300 rounded"
                        />
                      )}
                    />
                  ) : (
                    <input
                      type="checkbox"
                      checked={configuration.ui.notifications}
                      disabled
                      className="h-4 w-4 text-indigo-600 border-gray-300 rounded opacity-50"
                    />
                  )}
                  <label className="ml-2 block text-sm text-gray-900">
                    Enable Notifications
                  </label>
                </div>

                <div className="flex items-center">
                  {isEditing ? (
                    <Controller
                      name="ui.autoSave"
                      control={control}
                      render={({ field }) => (
                        <input
                          name={field.name}
                          ref={field.ref}
                          onBlur={field.onBlur}
                          onChange={field.onChange}
                          type="checkbox"
                          checked={field.value}
                          className="h-4 w-4 text-indigo-600 focus:ring-indigo-500 border-gray-300 rounded"
                        />
                      )}
                    />
                  ) : (
                    <input
                      type="checkbox"
                      checked={configuration.ui.autoSave}
                      disabled
                      className="h-4 w-4 text-indigo-600 border-gray-300 rounded opacity-50"
                    />
                  )}
                  <label className="ml-2 block text-sm text-gray-900">
                    Auto-save ({configuration.ui.saveDelay}s delay)
                  </label>
                </div>
              </div>
            </div>
          )}
        </div>
      </form>
    </div>
  );
};

export default GlobalConfigurationPanel;