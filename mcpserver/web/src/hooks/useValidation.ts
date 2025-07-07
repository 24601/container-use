import { useState, useEffect } from 'react';
import { api } from '../services/api';

interface ValidationError {
  field: string;
  message: string;
  code: string;
  value?: any;
}

interface ValidationResult {
  valid: boolean;
  errors: ValidationError[];
  warnings: ValidationError[];
  suggestions: string[];
}

interface UseValidationOptions {
  validateOnChange?: boolean;
  debounceMs?: number;
}

export function useValidation(options: UseValidationOptions = {}) {
  const [validationResult, setValidationResult] = useState<ValidationResult | null>(null);
  const [isValidating, setIsValidating] = useState(false);
  const [lastValidationTime, setLastValidationTime] = useState<Date | null>(null);

  const { validateOnChange = false, debounceMs = 300 } = options;

  const validateConfiguration = async (configuration: any): Promise<ValidationResult> => {
    setIsValidating(true);
    
    try {
      const response = await api.post('/api/configuration/validate', configuration);
      const result = response.data as ValidationResult;
      
      setValidationResult(result);
      setLastValidationTime(new Date());
      
      return result;
    } catch (error: any) {
      // Handle API errors
      const result: ValidationResult = {
        valid: false,
        errors: [
          {
            field: 'api',
            message: error.response?.data?.message || 'Validation request failed',
            code: 'API_ERROR',
          },
        ],
        warnings: [],
        suggestions: [],
      };
      
      setValidationResult(result);
      return result;
    } finally {
      setIsValidating(false);
    }
  };

  const testConfiguration = async (configuration: any) => {
    setIsValidating(true);
    
    try {
      const response = await api.post('/api/configuration/test', configuration);
      return response.data;
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Configuration test failed');
    } finally {
      setIsValidating(false);
    }
  };

  const clearValidation = () => {
    setValidationResult(null);
    setLastValidationTime(null);
  };

  // Debounced validation for real-time scenarios
  const debouncedValidate = (configuration: any) => {
    if (!validateOnChange) return;

    const timer = setTimeout(() => {
      validateConfiguration(configuration);
    }, debounceMs);

    return () => clearTimeout(timer);
  };

  // Validation state helpers
  const hasErrors = validationResult && !validationResult.valid;
  const hasWarnings = validationResult && validationResult.warnings.length > 0;
  const errorCount = validationResult?.errors.length || 0;
  const warningCount = validationResult?.warnings.length || 0;

  // Field-specific error helpers
  const getFieldErrors = (fieldPath: string): ValidationError[] => {
    if (!validationResult) return [];
    
    return validationResult.errors.filter(error => 
      error.field === fieldPath || error.field.startsWith(fieldPath + '.')
    );
  };

  const getFieldWarnings = (fieldPath: string): ValidationError[] => {
    if (!validationResult) return [];
    
    return validationResult.warnings.filter(warning => 
      warning.field === fieldPath || warning.field.startsWith(fieldPath + '.')
    );
  };

  const hasFieldErrors = (fieldPath: string): boolean => {
    return getFieldErrors(fieldPath).length > 0;
  };

  const hasFieldWarnings = (fieldPath: string): boolean => {
    return getFieldWarnings(fieldPath).length > 0;
  };

  const getFieldValidationState = (fieldPath: string): 'valid' | 'warning' | 'error' | 'unknown' => {
    if (!validationResult) return 'unknown';
    
    if (hasFieldErrors(fieldPath)) return 'error';
    if (hasFieldWarnings(fieldPath)) return 'warning';
    
    return 'valid';
  };

  // Schema-based client-side validation helpers
  const validateField = (fieldPath: string, value: any, schema?: any): ValidationError[] => {
    const errors: ValidationError[] = [];

    // Basic client-side validation
    switch (fieldPath) {
      case 'version':
        if (!value) {
          errors.push({
            field: fieldPath,
            message: 'Version is required',
            code: 'REQUIRED_FIELD',
          });
        } else if (!/^\d+\.\d+\.\d+$/.test(value)) {
          errors.push({
            field: fieldPath,
            message: 'Version must be in semver format (x.y.z)',
            code: 'INVALID_FORMAT',
            value,
          });
        }
        break;
        
      case 'global.mcpServers':
        if (!value || Object.keys(value).length === 0) {
          errors.push({
            field: fieldPath,
            message: 'At least one MCP server must be configured',
            code: 'REQUIRED_FIELD',
          });
        }
        break;
        
      default:
        // Generic validation for common patterns
        if (fieldPath.includes('email') && value) {
          const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
          if (!emailRegex.test(value)) {
            errors.push({
              field: fieldPath,
              message: 'Invalid email format',
              code: 'INVALID_EMAIL',
              value,
            });
          }
        }
        
        if (fieldPath.includes('timeout') && value !== undefined) {
          if (value <= 0) {
            errors.push({
              field: fieldPath,
              message: 'Timeout must be positive',
              code: 'INVALID_VALUE',
              value,
            });
          }
        }
    }

    return errors;
  };

  return {
    // State
    validationResult,
    isValidating,
    lastValidationTime,
    
    // Actions
    validateConfiguration,
    testConfiguration,
    clearValidation,
    debouncedValidate,
    
    // Helpers
    hasErrors,
    hasWarnings,
    errorCount,
    warningCount,
    
    // Field-specific helpers
    getFieldErrors,
    getFieldWarnings,
    hasFieldErrors,
    hasFieldWarnings,
    getFieldValidationState,
    validateField,
  };
}

// Validation utility functions
export const ValidationUtils = {
  formatErrorMessage: (error: ValidationError): string => {
    return `${error.field}: ${error.message}`;
  },

  groupErrorsByField: (errors: ValidationError[]): Record<string, ValidationError[]> => {
    return errors.reduce((groups, error) => {
      const field = error.field.split('.')[0];
      if (!groups[field]) {
        groups[field] = [];
      }
      groups[field].push(error);
      return groups;
    }, {} as Record<string, ValidationError[]>);
  },

  getSeverityColor: (severity: 'error' | 'warning' | 'info'): string => {
    switch (severity) {
      case 'error':
        return 'text-red-600 bg-red-50 border-red-200';
      case 'warning':
        return 'text-yellow-600 bg-yellow-50 border-yellow-200';
      case 'info':
        return 'text-blue-600 bg-blue-50 border-blue-200';
      default:
        return 'text-gray-600 bg-gray-50 border-gray-200';
    }
  },

  getSeverityIcon: (severity: 'error' | 'warning' | 'info'): string => {
    switch (severity) {
      case 'error':
        return '❌';
      case 'warning':
        return '⚠️';
      case 'info':
        return 'ℹ️';
      default:
        return '•';
    }
  },
};

export type { ValidationError, ValidationResult };