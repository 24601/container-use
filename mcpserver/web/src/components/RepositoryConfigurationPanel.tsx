import React from 'react';
import { RepositoryConfiguration } from '../types/configuration';

interface RepositoryConfigurationPanelProps {
  repositories: Record<string, RepositoryConfiguration>;
}

const RepositoryConfigurationPanel: React.FC<RepositoryConfigurationPanelProps> = ({ repositories }) => {
  
  const repoEntries = Object.entries(repositories);

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-xl font-semibold text-gray-900">Repository Configuration</h2>
        <button
          type="button"
          className="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
        >
          Add Repository
        </button>
      </div>

      {repoEntries.length === 0 ? (
        <div className="text-center py-12">
          <p className="text-gray-500">No repository configurations found.</p>
          <p className="text-sm text-gray-400 mt-2">Add a repository configuration to get started.</p>
        </div>
      ) : (
        <div className="grid grid-cols-1 gap-6">
          {repoEntries.map(([repoId, config]) => (
            <div key={repoId} className="bg-white border border-gray-200 rounded-lg p-6">
              <div className="flex items-center justify-between mb-4">
                <h3 className="text-lg font-medium text-gray-900">{repoId}</h3>
                <div className="flex items-center space-x-2">
                  {config.inherit ? (
                    <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                      Inherits Global
                    </span>
                  ) : (
                    <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800">
                      Custom Config
                    </span>
                  )}
                </div>
              </div>
              
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
                <div>
                  <span className="font-medium text-gray-700">Max Environments:</span>
                  <span className="ml-2 text-gray-900">{config.environment.maxEnvironments}</span>
                </div>
                <div>
                  <span className="font-medium text-gray-700">Auto Cleanup:</span>
                  <span className="ml-2 text-gray-900">{config.environment.autoCleanup ? 'Yes' : 'No'}</span>
                </div>
                <div>
                  <span className="font-medium text-gray-700">Cleanup Delay:</span>
                  <span className="ml-2 text-gray-900">{config.environment.cleanupDelay}s</span>
                </div>
                <div>
                  <span className="font-medium text-gray-700">Isolation Level:</span>
                  <span className="ml-2 text-gray-900">{config.environment.isolationLevel}</span>
                </div>
              </div>

              {config.security.customAllowlist && config.security.customAllowlist.length > 0 && (
                <div className="mt-4">
                  <span className="font-medium text-gray-700">Custom Allowlist:</span>
                  <div className="mt-1 flex flex-wrap gap-1">
                    {config.security.customAllowlist.map((item, index) => (
                      <span
                        key={index}
                        className="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-gray-100 text-gray-800"
                      >
                        {item}
                      </span>
                    ))}
                  </div>
                </div>
              )}

              <div className="mt-4 flex justify-end space-x-3">
                <button
                  type="button"
                  className="text-sm text-indigo-600 hover:text-indigo-800"
                >
                  Edit
                </button>
                <button
                  type="button"
                  className="text-sm text-red-600 hover:text-red-800"
                >
                  Delete
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
};

export default RepositoryConfigurationPanel;