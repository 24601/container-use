import React from 'react';
import {
  ExclamationCircleIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon,
  CheckCircleIcon,
} from '@heroicons/react/24/outline';
import clsx from 'clsx';
import { ValidationResult, ValidationError, ValidationUtils } from '../hooks/useValidation';

interface ValidationDisplayProps {
  validationResult: ValidationResult | null;
  showSummary?: boolean;
  showDetails?: boolean;
  className?: string;
}

const ValidationDisplay: React.FC<ValidationDisplayProps> = ({
  validationResult,
  showSummary = true,
  showDetails = true,
  className = '',
}) => {
  if (!validationResult) return null;

  const { valid, errors, warnings, suggestions } = validationResult;
  const hasIssues = errors.length > 0 || warnings.length > 0;

  return (
    <div className={clsx('space-y-4', className)}>
      {/* Validation Summary */}
      {showSummary && (
        <div
          className={clsx(
            'flex items-center p-3 rounded-lg border',
            valid && !hasIssues
              ? 'bg-green-50 border-green-200 text-green-800'
              : errors.length > 0
              ? 'bg-red-50 border-red-200 text-red-800'
              : 'bg-yellow-50 border-yellow-200 text-yellow-800'
          )}
        >
          {valid && !hasIssues ? (
            <CheckCircleIcon className="h-5 w-5 mr-2 text-green-600" />
          ) : errors.length > 0 ? (
            <ExclamationCircleIcon className="h-5 w-5 mr-2 text-red-600" />
          ) : (
            <ExclamationTriangleIcon className="h-5 w-5 mr-2 text-yellow-600" />
          )}
          <div>
            <span className="font-medium">
              {valid && !hasIssues
                ? 'Configuration is valid'
                : errors.length > 0
                ? `Configuration has ${errors.length} error${errors.length > 1 ? 's' : ''}`
                : `Configuration has ${warnings.length} warning${warnings.length > 1 ? 's' : ''}`}
            </span>
            {hasIssues && (
              <span className="ml-1 text-sm">
                {errors.length > 0 && warnings.length > 0
                  ? `and ${warnings.length} warning${warnings.length > 1 ? 's' : ''}`
                  : ''}
              </span>
            )}
          </div>
        </div>
      )}

      {/* Detailed Validation Results */}
      {showDetails && hasIssues && (
        <div className="space-y-3">
          {/* Errors */}
          {errors.length > 0 && (
            <div>
              <h4 className="text-sm font-medium text-red-800 mb-2 flex items-center">
                <ExclamationCircleIcon className="h-4 w-4 mr-1" />
                Errors ({errors.length})
              </h4>
              <div className="space-y-2">
                {errors.map((error, index) => (
                  <ValidationErrorItem key={index} error={error} severity="error" />
                ))}
              </div>
            </div>
          )}

          {/* Warnings */}
          {warnings.length > 0 && (
            <div>
              <h4 className="text-sm font-medium text-yellow-800 mb-2 flex items-center">
                <ExclamationTriangleIcon className="h-4 w-4 mr-1" />
                Warnings ({warnings.length})
              </h4>
              <div className="space-y-2">
                {warnings.map((warning, index) => (
                  <ValidationErrorItem key={index} error={warning} severity="warning" />
                ))}
              </div>
            </div>
          )}

          {/* Suggestions */}
          {suggestions.length > 0 && (
            <div>
              <h4 className="text-sm font-medium text-blue-800 mb-2 flex items-center">
                <InformationCircleIcon className="h-4 w-4 mr-1" />
                Suggestions ({suggestions.length})
              </h4>
              <div className="space-y-1">
                {suggestions.map((suggestion, index) => (
                  <div
                    key={index}
                    className="text-sm text-blue-700 bg-blue-50 p-2 rounded border border-blue-200"
                  >
                    💡 {suggestion}
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
};

interface ValidationErrorItemProps {
  error: ValidationError;
  severity: 'error' | 'warning';
}

const ValidationErrorItem: React.FC<ValidationErrorItemProps> = ({ error, severity }) => {
  const colorClasses = ValidationUtils.getSeverityColor(severity);
  const icon = ValidationUtils.getSeverityIcon(severity);

  return (
    <div className={clsx('p-3 rounded border text-sm', colorClasses)}>
      <div className="flex items-start">
        <span className="mr-2 text-base">{icon}</span>
        <div className="flex-1">
          <div className="flex items-center justify-between">
            <span className="font-medium">{error.field}</span>
            <span className="text-xs opacity-75 ml-2">{error.code}</span>
          </div>
          <p className="mt-1">{error.message}</p>
          {error.value !== undefined && (
            <div className="mt-2 text-xs opacity-75">
              <span className="font-medium">Value:</span>{' '}
              <code className="bg-black bg-opacity-10 px-1 rounded">
                {typeof error.value === 'string' ? error.value : JSON.stringify(error.value)}
              </code>
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

interface FieldValidationProps {
  fieldPath: string;
  validationResult: ValidationResult | null;
  children: React.ReactNode;
  className?: string;
}

export const FieldValidation: React.FC<FieldValidationProps> = ({
  fieldPath,
  validationResult,
  children,
  className = '',
}) => {
  if (!validationResult) {
    return <div className={className}>{children}</div>;
  }

  const fieldErrors = validationResult.errors.filter(
    (error) => error.field === fieldPath || error.field.startsWith(fieldPath + '.')
  );
  const fieldWarnings = validationResult.warnings.filter(
    (warning) => warning.field === fieldPath || warning.field.startsWith(fieldPath + '.')
  );

  const hasErrors = fieldErrors.length > 0;
  const hasWarnings = fieldWarnings.length > 0;

  return (
    <div className={clsx('space-y-2', className)}>
      {children}
      
      {/* Field-specific errors */}
      {hasErrors && (
        <div className="space-y-1">
          {fieldErrors.map((error, index) => (
            <div
              key={index}
              className="text-sm text-red-600 bg-red-50 p-2 rounded border border-red-200 flex items-start"
            >
              <ExclamationCircleIcon className="h-4 w-4 mr-2 mt-0.5 flex-shrink-0" />
              <span>{error.message}</span>
            </div>
          ))}
        </div>
      )}

      {/* Field-specific warnings */}
      {hasWarnings && !hasErrors && (
        <div className="space-y-1">
          {fieldWarnings.map((warning, index) => (
            <div
              key={index}
              className="text-sm text-yellow-600 bg-yellow-50 p-2 rounded border border-yellow-200 flex items-start"
            >
              <ExclamationTriangleIcon className="h-4 w-4 mr-2 mt-0.5 flex-shrink-0" />
              <span>{warning.message}</span>
            </div>
          ))}
        </div>
      )}
    </div>
  );
};

interface ValidationButtonProps {
  onClick: () => void;
  isValidating: boolean;
  validationResult: ValidationResult | null;
  children?: React.ReactNode;
  className?: string;
}

export const ValidationButton: React.FC<ValidationButtonProps> = ({
  onClick,
  isValidating,
  validationResult,
  children = 'Validate',
  className = '',
}) => {
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={isValidating}
      className={clsx(
        'inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium focus:outline-none focus:ring-2 focus:ring-offset-2',
        validationResult?.valid
          ? 'text-green-700 bg-green-100 hover:bg-green-200 focus:ring-green-500'
          : validationResult && !validationResult.valid
          ? 'text-red-700 bg-red-100 hover:bg-red-200 focus:ring-red-500'
          : 'text-gray-700 bg-white hover:bg-gray-50 focus:ring-indigo-500 border-gray-300',
        isValidating && 'opacity-50 cursor-not-allowed',
        className
      )}
    >
      {isValidating ? (
        <>
          <svg className="animate-spin -ml-1 mr-2 h-4 w-4" fill="none" viewBox="0 0 24 24">
            <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
            <path
              className="opacity-75"
              fill="currentColor"
              d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
            />
          </svg>
          Validating...
        </>
      ) : (
        <>
          {validationResult?.valid ? (
            <CheckCircleIcon className="h-4 w-4 mr-2" />
          ) : validationResult && !validationResult.valid ? (
            <ExclamationCircleIcon className="h-4 w-4 mr-2" />
          ) : null}
          {children}
        </>
      )}
    </button>
  );
};

export default ValidationDisplay;