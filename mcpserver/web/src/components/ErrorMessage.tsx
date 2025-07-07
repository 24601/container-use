import React from 'react';
import { ExclamationTriangleIcon, InformationCircleIcon, ArrowPathIcon } from '@heroicons/react/24/outline';

interface ErrorMessageProps {
  message: string;
  title?: string;
  type?: 'error' | 'warning' | 'info';
  details?: string;
  suggestions?: string[];
  onRetry?: () => void;
  onDismiss?: () => void;
  className?: string;
}

const ErrorMessage: React.FC<ErrorMessageProps> = ({ 
  message, 
  title = 'Error',
  type = 'error',
  details,
  suggestions = [],
  onRetry, 
  onDismiss,
  className = ''
}) => {
  const getStyles = () => {
    switch (type) {
      case 'warning':
        return {
          container: 'bg-yellow-50 border-yellow-200',
          icon: 'text-yellow-400',
          title: 'text-yellow-800',
          message: 'text-yellow-700',
          button: 'bg-yellow-50 text-yellow-800 hover:bg-yellow-100 border-yellow-200',
        };
      case 'info':
        return {
          container: 'bg-blue-50 border-blue-200',
          icon: 'text-blue-400',
          title: 'text-blue-800',
          message: 'text-blue-700',
          button: 'bg-blue-50 text-blue-800 hover:bg-blue-100 border-blue-200',
        };
      default:
        return {
          container: 'bg-red-50 border-red-200',
          icon: 'text-red-400',
          title: 'text-red-800',
          message: 'text-red-700',
          button: 'bg-red-50 text-red-800 hover:bg-red-100 border-red-200',
        };
    }
  };

  const styles = getStyles();
  const IconComponent = type === 'info' ? InformationCircleIcon : ExclamationTriangleIcon;

  return (
    <div className={`rounded-md border p-4 ${styles.container} ${className}`}>
      <div className="flex">
        <div className="flex-shrink-0">
          <IconComponent className={`h-5 w-5 ${styles.icon}`} aria-hidden="true" />
        </div>
        <div className="ml-3 flex-1">
          <h3 className={`text-sm font-medium ${styles.title}`}>{title}</h3>
          <div className={`mt-2 text-sm ${styles.message}`}>
            <p>{message}</p>
            
            {details && (
              <details className="mt-2">
                <summary className="cursor-pointer font-medium">
                  More details
                </summary>
                <div className="mt-2 text-xs">
                  <pre className="whitespace-pre-wrap">{details}</pre>
                </div>
              </details>
            )}

            {suggestions.length > 0 && (
              <div className="mt-3">
                <p className="font-medium mb-1">Suggestions:</p>
                <ul className="list-disc list-inside space-y-1 text-xs">
                  {suggestions.map((suggestion, index) => (
                    <li key={index}>{suggestion}</li>
                  ))}
                </ul>
              </div>
            )}
          </div>
          
          {(onRetry || onDismiss) && (
            <div className="mt-4 flex gap-2">
              {onRetry && (
                <button
                  type="button"
                  onClick={onRetry}
                  className={`inline-flex items-center text-sm font-medium rounded-md px-3 py-1 border ${styles.button} transition-colors`}
                >
                  <ArrowPathIcon className="h-4 w-4 mr-1" />
                  Try again
                </button>
              )}
              {onDismiss && (
                <button
                  type="button"
                  onClick={onDismiss}
                  className={`text-sm font-medium rounded-md px-3 py-1 border ${styles.button} transition-colors`}
                >
                  Dismiss
                </button>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

export default ErrorMessage;