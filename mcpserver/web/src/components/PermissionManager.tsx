import React from 'react';
import { ConfigRole, UserAssignment, Team } from '../types/configuration';

interface PermissionManagerProps {
  roles: Record<string, ConfigRole>;
  users: Record<string, UserAssignment>;
  teams?: Record<string, Team>;
}

const PermissionManager: React.FC<PermissionManagerProps> = ({ roles, users, teams }) => {
  const roleEntries = Object.entries(roles);
  const userEntries = Object.entries(users);
  const teamEntries = teams ? Object.entries(teams) : [];

  return (
    <div className="space-y-8">
      <div className="flex items-center justify-between">
        <h2 className="text-xl font-semibold text-gray-900">Permission Management</h2>
        <div className="flex space-x-3">
          <button
            type="button"
            className="inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
          >
            Add Role
          </button>
          <button
            type="button"
            className="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
          >
            Add User
          </button>
        </div>
      </div>

      {/* Roles Section */}
      <div>
        <h3 className="text-lg font-medium text-gray-900 mb-4">Roles</h3>
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {roleEntries.map(([roleId, role]) => (
            <div key={roleId} className="bg-white border border-gray-200 rounded-lg p-4">
              <div className="flex items-center justify-between mb-3">
                <h4 className="font-medium text-gray-900">{role.name}</h4>
                {role.isSystem && (
                  <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-gray-100 text-gray-800">
                    System
                  </span>
                )}
              </div>
              <p className="text-sm text-gray-600 mb-3">{role.description}</p>
              <div className="text-sm text-gray-500">
                {role.permissions.length} permission{role.permissions.length !== 1 ? 's' : ''}
              </div>
              <div className="mt-3 flex justify-end space-x-2">
                <button
                  type="button"
                  className="text-sm text-indigo-600 hover:text-indigo-800"
                >
                  View
                </button>
                {!role.isSystem && (
                  <button
                    type="button"
                    className="text-sm text-red-600 hover:text-red-800"
                  >
                    Delete
                  </button>
                )}
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* Users Section */}
      <div>
        <h3 className="text-lg font-medium text-gray-900 mb-4">Users</h3>
        <div className="bg-white shadow overflow-hidden sm:rounded-md">
          <ul className="divide-y divide-gray-200">
            {userEntries.map(([userId, user]) => (
              <li key={userId}>
                <div className="px-4 py-4 sm:px-6">
                  <div className="flex items-center justify-between">
                    <div className="flex items-center">
                      <div className="flex-shrink-0">
                        <div className="h-10 w-10 rounded-full bg-indigo-500 flex items-center justify-center">
                          <span className="text-sm font-medium text-white">
                            {user.name.split(' ').map(n => n[0]).join('').toUpperCase()}
                          </span>
                        </div>
                      </div>
                      <div className="ml-4">
                        <div className="text-sm font-medium text-gray-900">{user.name}</div>
                        <div className="text-sm text-gray-500">{user.email}</div>
                      </div>
                    </div>
                    <div className="flex items-center space-x-4">
                      <div className="flex flex-wrap gap-1">
                        {user.roles.map((roleId) => (
                          <span
                            key={roleId}
                            className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-blue-100 text-blue-800"
                          >
                            {roles[roleId]?.name || roleId}
                          </span>
                        ))}
                      </div>
                      <div className="flex items-center space-x-2">
                        <span className={`inline-flex items-center px-2 py-1 rounded-full text-xs font-medium ${
                          user.status === 'active' 
                            ? 'bg-green-100 text-green-800' 
                            : 'bg-gray-100 text-gray-800'
                        }`}>
                          {user.status}
                        </span>
                        <button
                          type="button"
                          className="text-sm text-indigo-600 hover:text-indigo-800"
                        >
                          Edit
                        </button>
                      </div>
                    </div>
                  </div>
                </div>
              </li>
            ))}
          </ul>
        </div>
      </div>

      {/* Teams Section */}
      {teamEntries.length > 0 && (
        <div>
          <h3 className="text-lg font-medium text-gray-900 mb-4">Teams</h3>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {teamEntries.map(([teamId, team]) => (
              <div key={teamId} className="bg-white border border-gray-200 rounded-lg p-4">
                <div className="flex items-center justify-between mb-3">
                  <h4 className="font-medium text-gray-900">{team.name}</h4>
                  <span className="text-sm text-gray-500">
                    {team.members.length} member{team.members.length !== 1 ? 's' : ''}
                  </span>
                </div>
                <p className="text-sm text-gray-600 mb-3">{team.description}</p>
                <div className="flex justify-end space-x-2">
                  <button
                    type="button"
                    className="text-sm text-indigo-600 hover:text-indigo-800"
                  >
                    Manage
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
        </div>
      )}
    </div>
  );
};

export default PermissionManager;