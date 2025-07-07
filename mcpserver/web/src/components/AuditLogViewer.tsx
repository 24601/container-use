import React, { useState } from 'react';
import { useAuditLog, useExportAuditLog } from '../hooks/useConfiguration';
import { AuditEntry } from '../types/configuration';
import LoadingSpinner from './LoadingSpinner';
import ErrorMessage from './ErrorMessage';
import { CloudArrowDownIcon } from '@heroicons/react/24/outline';

const AuditLogViewer: React.FC = () => {
  const [filters, setFilters] = useState({
    start_date: '',
    end_date: '',
    user_id: '',
    action: '',
    resource: '',
    limit: 50,
    offset: 0,
  });

  const { data: auditData, isLoading, error, refetch } = useAuditLog(filters);
  const exportAuditLog = useExportAuditLog();

  const handleFilterChange = (key: string, value: string | number) => {
    setFilters(prev => ({
      ...prev,
      [key]: value,
      offset: key !== 'offset' ? 0 : (value as number), // Reset offset when other filters change
    }));
  };

  const handleExport = (format: 'csv' | 'json') => {
    exportAuditLog.mutate({
      format,
      params: {
        start_date: filters.start_date,
        end_date: filters.end_date,
        user_id: filters.user_id,
        action: filters.action,
        resource: filters.resource,
      },
    });
  };

  const formatTimestamp = (timestamp: string) => {
    return new Date(timestamp).toLocaleString();
  };

  const getActionColor = (action: string) => {
    if (action.includes('create')) return 'bg-green-100 text-green-800';
    if (action.includes('update')) return 'bg-blue-100 text-blue-800';
    if (action.includes('delete')) return 'bg-red-100 text-red-800';
    return 'bg-gray-100 text-gray-800';
  };

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <LoadingSpinner />
      </div>
    );
  }

  if (error) {
    return (
      <ErrorMessage
        message="Failed to load audit log"
        onRetry={() => refetch()}
      />
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-xl font-semibold text-gray-900">Audit Log</h2>
        <div className="flex space-x-3">
          <button
            type="button"
            onClick={() => handleExport('csv')}
            disabled={exportAuditLog.isLoading}
            className="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50"
          >
            {exportAuditLog.isLoading ? (
              <LoadingSpinner className="h-4 w-4 mr-2" />
            ) : (
              <CloudArrowDownIcon className="h-4 w-4 mr-2" />
            )}
            Export CSV
          </button>
          <button
            type="button"
            onClick={() => handleExport('json')}
            disabled={exportAuditLog.isLoading}
            className="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50"
          >
            {exportAuditLog.isLoading ? (
              <LoadingSpinner className="h-4 w-4 mr-2" />
            ) : (
              <CloudArrowDownIcon className="h-4 w-4 mr-2" />
            )}
            Export JSON
          </button>
        </div>
      </div>

      {/* Filters */}
      <div className="bg-white p-4 rounded-lg border border-gray-200">
        <h3 className="text-sm font-medium text-gray-900 mb-3">Filters</h3>
        <div className="grid grid-cols-1 md:grid-cols-3 lg:grid-cols-5 gap-4">
          <div>
            <label className="block text-xs font-medium text-gray-700 mb-1">
              Start Date
            </label>
            <input
              type="date"
              value={filters.start_date}
              onChange={(e) => handleFilterChange('start_date', e.target.value)}
              className="block w-full border-gray-300 rounded-md shadow-sm focus:ring-indigo-500 focus:border-indigo-500 text-sm"
            />
          </div>
          <div>
            <label className="block text-xs font-medium text-gray-700 mb-1">
              End Date
            </label>
            <input
              type="date"
              value={filters.end_date}
              onChange={(e) => handleFilterChange('end_date', e.target.value)}
              className="block w-full border-gray-300 rounded-md shadow-sm focus:ring-indigo-500 focus:border-indigo-500 text-sm"
            />
          </div>
          <div>
            <label className="block text-xs font-medium text-gray-700 mb-1">
              User ID
            </label>
            <input
              type="text"
              value={filters.user_id}
              onChange={(e) => handleFilterChange('user_id', e.target.value)}
              placeholder="Filter by user"
              className="block w-full border-gray-300 rounded-md shadow-sm focus:ring-indigo-500 focus:border-indigo-500 text-sm"
            />
          </div>
          <div>
            <label className="block text-xs font-medium text-gray-700 mb-1">
              Action
            </label>
            <input
              type="text"
              value={filters.action}
              onChange={(e) => handleFilterChange('action', e.target.value)}
              placeholder="Filter by action"
              className="block w-full border-gray-300 rounded-md shadow-sm focus:ring-indigo-500 focus:border-indigo-500 text-sm"
            />
          </div>
          <div>
            <label className="block text-xs font-medium text-gray-700 mb-1">
              Resource
            </label>
            <input
              type="text"
              value={filters.resource}
              onChange={(e) => handleFilterChange('resource', e.target.value)}
              placeholder="Filter by resource"
              className="block w-full border-gray-300 rounded-md shadow-sm focus:ring-indigo-500 focus:border-indigo-500 text-sm"
            />
          </div>
        </div>
      </div>

      {/* Audit Log Entries */}
      {auditData?.data.entries.length === 0 ? (
        <div className="text-center py-12">
          <p className="text-gray-500">No audit entries found.</p>
        </div>
      ) : (
        <div className="bg-white shadow overflow-hidden sm:rounded-md">
          <ul className="divide-y divide-gray-200">
            {auditData?.data.entries.map((entry: AuditEntry) => (
              <li key={entry.id} className="px-4 py-4 sm:px-6">
                <div className="flex items-center justify-between">
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center space-x-3">
                      <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${getActionColor(entry.action)}`}>
                        {entry.action}
                      </span>
                      <span className="text-sm font-medium text-gray-900">
                        {entry.resource}
                      </span>
                      <span className="text-sm text-gray-500">
                        by {entry.userId}
                      </span>
                    </div>
                    <div className="mt-1 text-sm text-gray-500">
                      {formatTimestamp(entry.timestamp)}
                    </div>
                    {entry.changes.length > 0 && (
                      <div className="mt-2">
                        <details className="text-sm">
                          <summary className="cursor-pointer text-indigo-600 hover:text-indigo-800">
                            View {entry.changes.length} change{entry.changes.length !== 1 ? 's' : ''}
                          </summary>
                          <div className="mt-2 pl-4 border-l-2 border-gray-200">
                            {entry.changes.map((change, index) => (
                              <div key={index} className="mb-2">
                                <span className="font-medium">{change.path}:</span>
                                <span className="ml-2 text-gray-600">
                                  {JSON.stringify(change.oldValue)} → {JSON.stringify(change.newValue)}
                                </span>
                              </div>
                            ))}
                          </div>
                        </details>
                      </div>
                    )}
                  </div>
                </div>
              </li>
            ))}
          </ul>

          {/* Pagination */}
          {auditData && auditData.data.total > auditData.data.limit && (
            <div className="bg-white px-4 py-3 border-t border-gray-200 sm:px-6">
              <div className="flex items-center justify-between">
                <div className="text-sm text-gray-700">
                  Showing {auditData.data.offset + 1} to{' '}
                  {Math.min(auditData.data.offset + auditData.data.limit, auditData.data.total)} of{' '}
                  {auditData.data.total} results
                </div>
                <div className="flex space-x-2">
                  <button
                    type="button"
                    onClick={() => handleFilterChange('offset', Math.max(0, filters.offset - filters.limit))}
                    disabled={filters.offset === 0}
                    className="px-3 py-1 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    Previous
                  </button>
                  <button
                    type="button"
                    onClick={() => handleFilterChange('offset', filters.offset + filters.limit)}
                    disabled={filters.offset + filters.limit >= (auditData?.data.total || 0)}
                    className="px-3 py-1 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    Next
                  </button>
                </div>
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
};

export default AuditLogViewer;