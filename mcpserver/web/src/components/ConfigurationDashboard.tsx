import React, { useState } from 'react';
import { Tab } from '@headlessui/react';
import {
  Cog6ToothIcon,
  ServerStackIcon,
  UserGroupIcon,
  DocumentTextIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon,
  CloudArrowUpIcon,
  CloudArrowDownIcon,
} from '@heroicons/react/24/outline';
import clsx from 'clsx';
import { useConfiguration } from '../hooks/useConfiguration';
import GlobalConfigurationPanel from './GlobalConfigurationPanel';
import RepositoryConfigurationPanel from './RepositoryConfigurationPanel';
import PermissionManager from './PermissionManager';
import AuditLogViewer from './AuditLogViewer';
import LoadingSpinner from './LoadingSpinner';
import ErrorMessage from './ErrorMessage';
import ErrorBoundary from './ErrorBoundary';

const ConfigurationDashboard: React.FC = () => {
  const [selectedTabIndex, setSelectedTabIndex] = useState(0);
  const { data: configuration, isLoading, error, refetch } = useConfiguration();

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <LoadingSpinner />
      </div>
    );
  }

  if (error) {
    const errorDetails = (error as any)?.apiError;
    return (
      <ErrorMessage
        message={errorDetails?.message || "Failed to load configuration"}
        details={errorDetails?.details ? JSON.stringify(errorDetails.details, null, 2) : undefined}
        suggestions={errorDetails?.suggestions}
        onRetry={() => refetch()}
      />
    );
  }

  if (!configuration) {
    return <ErrorMessage message="No configuration data available" />;
  }

  const tabs = [
    {
      name: 'Global',
      icon: Cog6ToothIcon,
      component: <GlobalConfigurationPanel configuration={configuration.data.global} />,
    },
    {
      name: 'Repositories',
      icon: ServerStackIcon,
      component: <RepositoryConfigurationPanel repositories={configuration.data.repositories} />,
    },
    {
      name: 'Permissions',
      icon: UserGroupIcon,
      component: (
        <PermissionManager
          roles={configuration.data.roles}
          users={configuration.data.users}
          teams={configuration.data.teams}
        />
      ),
    },
    {
      name: 'Audit Log',
      icon: DocumentTextIcon,
      component: <AuditLogViewer />,
    },
  ];

  // Calculate status information
  const serverStatus = Object.entries(configuration.data.global.mcpServers).map(([name, server]) => ({
    name,
    enabled: (server as any).enabled,
    status: (server as any).enabled ? 'active' : 'inactive',
  }));

  const activeServers = serverStatus.filter(s => s.enabled).length;
  const totalServers = serverStatus.length;
  const repositoryCount = Object.keys(configuration.data.repositories).length;
  const hasWarnings = serverStatus.some(s => !s.enabled);

  return (
    <ErrorBoundary>
      {/* Skip Navigation Link */}
      <a 
        href="#main-content" 
        className="sr-only focus:not-sr-only focus:absolute focus:top-4 focus:left-4 bg-blue-600 text-white px-4 py-2 rounded z-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
      >
        Skip to main content
      </a>
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8" id="main-content">
      {/* Header */}
      <div className="mb-8">
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold text-gray-900">Amp Configuration Management</h1>
            <nav className="flex" aria-label="Breadcrumb">
              <ol className="flex items-center space-x-2 text-sm text-gray-500">
                <li>Settings</li>
                <li>&gt;</li>
                <li className="text-gray-900 font-medium">MCP Configuration</li>
              </ol>
            </nav>
          </div>
          <div className="flex space-x-3">
            <button
              type="button"
              className="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
              aria-label="Import configuration from file"
            >
              <CloudArrowDownIcon className="h-4 w-4 mr-2" aria-hidden="true" />
              Import
            </button>
            <button
              type="button"
              className="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
              aria-label="Export configuration to file"
            >
              <CloudArrowUpIcon className="h-4 w-4 mr-2" aria-hidden="true" />
              Export
            </button>
            <button
              type="button"
              className="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
              aria-label="Create new configuration"
            >
              + New Configuration
            </button>
          </div>
        </div>
      </div>

      {/* Status Bar */}
      <div className="bg-white shadow rounded-lg p-6 mb-8">
        <div className="flex items-center justify-between">
          <div className="flex items-center space-x-6">
            <div className="flex items-center">
              <CheckCircleIcon className="h-5 w-5 text-green-500 mr-2" aria-hidden="true" />
              <span className="text-sm font-medium text-gray-900">
                <span className="sr-only">Status: </span>
                Configuration Active
              </span>
            </div>
            <div className="text-sm text-gray-500">
              <span className="sr-only">Last updated on </span>
              Last Updated: <time dateTime={configuration.data.metadata.updatedAt}>
                {new Date(configuration.data.metadata.updatedAt).toLocaleString()}
              </time>
            </div>
          </div>
          <div className="flex items-center space-x-6">
            <div className="flex items-center">
              <ServerStackIcon className="h-5 w-5 text-blue-500 mr-2" aria-hidden="true" />
              <span className="text-sm text-gray-900">
                <span className="sr-only">{activeServers} of {totalServers} servers are active. </span>
                {activeServers}/{totalServers} Servers Active
              </span>
            </div>
            <div className="flex items-center">
              <span className="text-sm text-gray-900">
                <span className="sr-only">{repositoryCount} configured repositories. </span>
                {repositoryCount} Repositories
              </span>
            </div>
            {hasWarnings && (
              <div className="flex items-center">
                <ExclamationTriangleIcon className="h-5 w-5 text-yellow-500 mr-2" aria-hidden="true" />
                <span className="text-sm text-yellow-600">
                  <span className="sr-only">Alert: Configuration has </span>
                  Warnings
                </span>
              </div>
            )}
          </div>
        </div>
      </div>

      {/* Quick Actions */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-8">
        <button 
          className="bg-white p-4 rounded-lg shadow hover:shadow-md transition-shadow duration-200 text-left focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
          aria-label="Quick Setup - Get started fast with default configuration"
        >
          <div className="flex items-center">
            <div className="bg-blue-100 p-2 rounded-lg mr-3" aria-hidden="true">
              <span className="text-xl">🚀</span>
            </div>
            <div>
              <h3 className="font-medium text-gray-900">Quick Setup</h3>
              <p className="text-sm text-gray-500">Get started fast</p>
            </div>
          </div>
        </button>
        <button 
          className="bg-white p-4 rounded-lg shadow hover:shadow-md transition-shadow duration-200 text-left focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
          aria-label="Advanced Configuration - Customize settings for your needs"
        >
          <div className="flex items-center">
            <div className="bg-purple-100 p-2 rounded-lg mr-3" aria-hidden="true">
              <span className="text-xl">🔧</span>
            </div>
            <div>
              <h3 className="font-medium text-gray-900">Advanced</h3>
              <p className="text-sm text-gray-500">Custom settings</p>
            </div>
          </div>
        </button>
        <button 
          className="bg-white p-4 rounded-lg shadow hover:shadow-md transition-shadow duration-200 text-left focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
          aria-label="Analytics Dashboard - View configuration usage metrics"
        >
          <div className="flex items-center">
            <div className="bg-green-100 p-2 rounded-lg mr-3" aria-hidden="true">
              <span className="text-xl">📊</span>
            </div>
            <div>
              <h3 className="font-medium text-gray-900">Analytics</h3>
              <p className="text-sm text-gray-500">View metrics</p>
            </div>
          </div>
        </button>
        <button 
          className="bg-white p-4 rounded-lg shadow hover:shadow-md transition-shadow duration-200 text-left focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
          aria-label="Team Management - Manage user access and permissions"
        >
          <div className="flex items-center">
            <div className="bg-orange-100 p-2 rounded-lg mr-3" aria-hidden="true">
              <span className="text-xl">👥</span>
            </div>
            <div>
              <h3 className="font-medium text-gray-900">Teams</h3>
              <p className="text-sm text-gray-500">Manage access</p>
            </div>
          </div>
        </button>
      </div>

      {/* Configuration Tabs */}
      <div className="bg-white shadow rounded-lg">
        <Tab.Group selectedIndex={selectedTabIndex} onChange={setSelectedTabIndex}>
          <Tab.List 
            className="flex space-x-1 rounded-t-lg bg-blue-900/20 p-1"
            aria-label="Configuration sections"
          >
            {tabs.map((tab, index) => (
              <Tab
                key={tab.name}
                className={({ selected }) =>
                  clsx(
                    'w-full rounded-lg py-2.5 text-sm font-medium leading-5',
                    'ring-white ring-opacity-60 ring-offset-2 ring-offset-blue-400 focus:outline-none focus:ring-2',
                    selected
                      ? 'bg-white text-blue-700 shadow'
                      : 'text-blue-100 hover:bg-white/[0.12] hover:text-white'
                  )
                }
                id={`tab-${index}`}
                aria-controls={`tabpanel-${index}`}
              >
                <div className="flex items-center justify-center space-x-2">
                  <tab.icon className="h-5 w-5" aria-hidden="true" />
                  <span>{tab.name}</span>
                </div>
              </Tab>
            ))}
          </Tab.List>
          <Tab.Panels className="mt-2">
            {tabs.map((tab, idx) => (
              <Tab.Panel
                key={idx}
                className={clsx(
                  'rounded-b-lg bg-white p-6',
                  'ring-white ring-opacity-60 ring-offset-2 ring-offset-blue-400 focus:outline-none focus:ring-2'
                )}
                id={`tabpanel-${idx}`}
                aria-labelledby={`tab-${idx}`}
              >
                {tab.component}
              </Tab.Panel>
            ))}
          </Tab.Panels>
        </Tab.Group>
      </div>
    </div>
    </ErrorBoundary>
  );
};

export default ConfigurationDashboard;