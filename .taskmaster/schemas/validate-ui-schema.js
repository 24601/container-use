#!/usr/bin/env node

/**
 * Validation script for the Amp UI Configuration Schema
 * Tests the schema against various configuration examples
 */

const Ajv = require('ajv');
const addFormats = require('ajv-formats');
const fs = require('fs');
const path = require('path');

// Initialize AJV with formats support
const ajv = new Ajv({ 
  allErrors: true, 
  verbose: true,
  strict: false // Allow schema keywords like 'examples'
});
addFormats(ajv);

const SCHEMA_PATH = './amp-ui-configuration-schema.json';
const TEST_CASES_DIR = './ui-test-cases';

console.log('🧪 Amp UI Configuration Schema Validation Test\n');

// Load schema
let schema;
try {
  const schemaContent = fs.readFileSync(SCHEMA_PATH, 'utf8');
  schema = JSON.parse(schemaContent);
  console.log('✅ Schema loaded successfully');
} catch (error) {
  console.error('❌ Error loading schema:', error.message);
  process.exit(1);
}

// Compile schema
let validate;
try {
  validate = ajv.compile(schema);
  console.log('✅ Schema compiled successfully\n');
} catch (error) {
  console.error('❌ Error compiling schema:', error.message);
  process.exit(1);
}

// Test cases for validation
const testCases = [
  {
    name: 'Valid Basic Configuration',
    config: {
      version: '1.2.0',
      global: {
        mcpServers: {
          'container-use': {
            command: 'cu',
            args: ['stdio'],
            allowlist: ['environment_create', 'environment_run_cmd']
          }
        }
      }
    },
    shouldPass: true
  },
  {
    name: 'Valid Enterprise Configuration with RBAC',
    config: {
      version: '1.2.0',
      global: {
        mcpServers: {
          'container-use': {
            command: 'cu',
            args: ['stdio'],
            allowlist: ['environment_*'],
            timeout: 120
          }
        },
        ui: {
          theme: 'dark',
          language: 'en-US',
          notifications: {
            enabled: true,
            level: 'warning'
          }
        },
        security: {
          authMethod: 'oauth2',
          sessionTimeout: 7200,
          requireMFA: true,
          auditLogging: true
        }
      },
      repositories: {
        'my-project': {
          mcpServers: {
            'container-use': {
              command: 'cu',
              args: ['--debug', 'stdio'],
              allowlist: ['*']
            }
          }
        }
      },
      roles: {
        admin: {
          displayName: 'Administrator',
          permissions: {
            canEditGlobal: true,
            canEditRepos: '*',
            canManageUsers: true
          }
        }
      },
      users: {
        'admin@example.com': {
          email: 'admin@example.com',
          displayName: 'Admin User',
          roles: ['admin'],
          enabled: true
        }
      },
      metadata: {
        createdBy: 'system',
        createdAt: '2025-07-07T06:00:00Z',
        updatedAt: '2025-07-07T06:00:00Z'
      }
    },
    shouldPass: true
  },
  {
    name: 'Invalid: Missing Required Fields',
    config: {
      version: '1.2.0'
      // Missing required 'global' field
    },
    shouldPass: false
  },
  {
    name: 'Invalid: Wrong Version Format',
    config: {
      version: '1.2',  // Should be x.y.z format
      global: {
        mcpServers: {
          'container-use': {
            command: 'cu',
            args: ['stdio'],
            allowlist: ['environment_create']
          }
        }
      }
    },
    shouldPass: false
  },
  {
    name: 'Invalid: Empty Allowlist',
    config: {
      version: '1.2.0',
      global: {
        mcpServers: {
          'container-use': {
            command: 'cu',
            args: ['stdio'],
            allowlist: []  // Should have at least one item
          }
        }
      }
    },
    shouldPass: false
  },
  {
    name: 'Invalid: Bad Email Format',
    config: {
      version: '1.2.0',
      global: {
        mcpServers: {
          'container-use': {
            command: 'cu',
            args: ['stdio'],
            allowlist: ['environment_create']
          }
        }
      },
      users: {
        'invalid-email': {
          email: 'not-an-email',  // Invalid email format
          displayName: 'Test User',
          roles: ['user']
        }
      }
    },
    shouldPass: false
  }
];

// Run tests
let passed = 0;
let failed = 0;

console.log('Running validation tests...\n');

testCases.forEach((testCase, index) => {
  console.log(`Test ${index + 1}: ${testCase.name}`);
  
  const isValid = validate(testCase.config);
  const testPassed = isValid === testCase.shouldPass;
  
  if (testPassed) {
    console.log(`✅ PASS - ${testCase.shouldPass ? 'Valid' : 'Invalid'} as expected`);
    passed++;
  } else {
    console.log(`❌ FAIL - Expected ${testCase.shouldPass ? 'valid' : 'invalid'}, got ${isValid ? 'valid' : 'invalid'}`);
    if (!isValid && validate.errors) {
      console.log('   Validation errors:');
      validate.errors.forEach(error => {
        console.log(`   - ${error.instancePath || 'root'}: ${error.message}`);
      });
    }
    failed++;
  }
  
  console.log('');
});

// Summary
console.log('📊 Test Summary:');
console.log(`✅ Passed: ${passed}`);
console.log(`❌ Failed: ${failed}`);
console.log(`📋 Total: ${testCases.length}`);

if (failed === 0) {
  console.log('\n🎉 All tests passed! The schema is working correctly.');
  process.exit(0);
} else {
  console.log('\n⚠️  Some tests failed. Please review the schema.');
  process.exit(1);
}