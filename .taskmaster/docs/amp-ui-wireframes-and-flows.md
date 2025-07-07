# Amp UI Configuration Management - Wireframes and User Flows

## Overview

This document contains wireframes and user flows for the Amp UI Configuration Management system, designed to provide an intuitive interface for managing Container Use MCP server settings.

## Design Principles

1. **Progressive Disclosure**: Show essential settings first, advanced options on demand
2. **Consistency**: Follow Amp's existing design patterns and component library
3. **Accessibility**: WCAG 2.1 AA compliant with keyboard navigation and screen reader support
4. **Responsive**: Mobile-first design that works across all device sizes
5. **Real-time Feedback**: Immediate validation and status updates

## User Flows

### Primary User Flow: Configuration Management

```
1. Navigation Entry Points
   ├── Amp Main Menu → Settings → MCP Configuration
   ├── Repository Settings → Container Use Configuration
   └── Quick Actions → Configuration Wizard

2. Configuration Overview
   ├── Global Settings Dashboard
   ├── Repository-Specific Settings
   ├── Team/Role Management
   └── Audit/History View

3. Configuration Actions
   ├── View Current Settings
   ├── Edit Configuration
   ├── Test Configuration
   ├── Save/Deploy Changes
   └── Rollback to Previous Version
```

### Secondary User Flows

#### New User Setup Flow
```
1. Welcome Screen → 2. Auto-Discovery → 3. Basic Settings → 4. Test Connection → 5. Complete Setup
```

#### Advanced User Flow
```
1. Settings Dashboard → 2. Advanced Options → 3. Custom Configurations → 4. Role Management → 5. Team Sharing
```

## Wireframes

### 1. Main Configuration Dashboard

```
┌─────────────────────────────────────────────────────────────┐
│ Amp Configuration Management                                 │
├─────────────────────────────────────────────────────────────┤
│ ┌─── Breadcrumb ───┐                          ┌─ Actions ─┐ │
│ │ Settings > MCP   │                          │ [+ New]   │ │
│ │ Configuration    │                          │ [Import]  │ │
│ └─────────────────┘                          │ [Export]  │ │
│                                              └───────────┘ │
│ ┌─── Status Bar ──────────────────────────────────────────┐ │
│ │ ✓ Configuration Active    Last Updated: 2 min ago     │ │
│ │ 🔧 3 Repositories        ⚠️ 1 Warning                 │ │
│ └─────────────────────────────────────────────────────────┘ │
│                                                            │
│ ┌─── Quick Actions ──────────────────────────────────────┐ │
│ │ [🚀 Quick Setup] [🔧 Advanced] [📊 Analytics] [👥 Teams] │ │
│ └─────────────────────────────────────────────────────────┘ │
│                                                            │
│ ┌─── Configuration Tabs ─────────────────────────────────┐ │
│ │ [Global] [Repositories] [Permissions] [Audit Log]      │ │
│ └─────────────────────────────────────────────────────────┘ │
│                                                            │
│ ┌─── Global Settings ────────────────────────────────────┐ │
│ │ Container Use MCP Server                               │ │
│ │ ┌─ Status: ✓ Active ──────────────── [Test] [Edit] ─┐ │
│ │ │ Command: cu stdio                                  │ │
│ │ │ Timeout: 120s                                      │ │
│ │ │ Allowlist: environment_*, list_*, inspect_*        │ │
│ │ └───────────────────────────────────────────────────┘ │
│ │                                                        │ │
│ │ UI Preferences                                         │ │
│ │ ┌─ Theme: Auto ──────────────────── [Dropdown] ─────┐ │
│ │ │ Language: English                                  │ │
│ │ │ Notifications: ✓ Enabled                           │ │
│ │ │ Auto-save: ✓ Enabled (5s delay)                   │ │
│ │ └───────────────────────────────────────────────────┘ │ │
│ └─────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

### 2. Repository-Specific Configuration

```
┌─────────────────────────────────────────────────────────────┐
│ Repository Configuration                                     │
├─────────────────────────────────────────────────────────────┤
│ ┌─── Repository Selector ────────────────────────────────┐ │
│ │ Current: container-use-mine          [▼ Switch Repo]  │ │
│ │ Status: ✓ Configured                                   │ │
│ └─────────────────────────────────────────────────────────┘ │
│                                                            │
│ ┌─── Inheritance Settings ───────────────────────────────┐ │
│ │ ⚙️ Inherit from Global: ✓ Enabled                      │ │
│ │ 🔧 Override Settings: [Show Override Panel]            │ │
│ └─────────────────────────────────────────────────────────┘ │
│                                                            │
│ ┌─── Repository Settings ────────────────────────────────┐ │
│ │ Environment Management                                  │ │
│ │ ┌─ Max Environments: [5      ] [Slider: 1-20]       ─┐ │
│ │ │ Auto-cleanup: ✓ Enabled (after 7 days)            │ │
│ │ │ Isolation Level: [Container ▼]                     │ │
│ │ └───────────────────────────────────────────────────┘ │
│ │                                                        │ │
│ │ Security Settings                                      │ │
│ │ ┌─ Command Allowlist ────────────────────────────────┐ │
│ │ │ [✓] environment_create    [✓] environment_list     │ │
│ │ │ [✓] environment_delete    [✓] environment_inspect  │ │
│ │ │ [✓] environment_merge     [✓] environment_watch    │ │
│ │ │ [✓] environment_checkout  [✓] environment_diff     │ │
│ │ │ [ ] environment_log       [ ] Custom commands      │ │
│ │ └───────────────────────────────────────────────────┘ │
│ └─────────────────────────────────────────────────────────┘ │
│                                                            │
│ ┌─── Actions ─────────────────────────────────────────────┐ │
│ │ [💾 Save Changes] [🧪 Test Config] [🔄 Reset to Global] │ │
│ └─────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

### 3. Permission Management

```
┌─────────────────────────────────────────────────────────────┐
│ Permission Management                                        │
├─────────────────────────────────────────────────────────────┤
│ ┌─── Role Management ─────────────────────────────────────┐ │
│ │ Current Roles                          [+ Create Role]  │ │
│ │ ┌─ Admin ──────────── [Edit] [Delete] ───────────────┐ │
│ │ │ • Full configuration access                         │ │
│ │ │ • User management                                   │ │
│ │ │ • Audit log access                                  │ │
│ │ │ Users: alice@company.com, bob@company.com           │ │
│ │ └───────────────────────────────────────────────────┘ │
│ │                                                        │ │
│ │ ┌─ Developer ───────── [Edit] [Delete] ───────────────┐ │
│ │ │ • Repository configuration                          │ │
│ │ │ • Environment management                            │ │
│ │ │ • Read-only global settings                         │ │
│ │ │ Users: dev-team@company.com                         │ │
│ │ └───────────────────────────────────────────────────┘ │
│ │                                                        │ │
│ │ ┌─ Viewer ──────────── [Edit] [Delete] ───────────────┐ │
│ │ │ • Read-only access                                  │ │
│ │ │ • Configuration viewing                             │ │
│ │ │ Users: guest@company.com                            │ │
│ │ └───────────────────────────────────────────────────┘ │
│ └─────────────────────────────────────────────────────────┘ │
│                                                            │
│ ┌─── User Assignment ─────────────────────────────────────┐ │
│ │ ┌─ Search Users ──────────────────────────── [🔍] ───┐ │
│ │ │ [Type username or email...]                        │ │
│ │ └───────────────────────────────────────────────────┘ │
│ │                                                        │ │
│ │ Pending Invitations                                    │ │
│ │ ┌─ newuser@company.com ──── Developer ──── [Resend] ─┐ │
│ │ │ Expires: 2024-07-15                                │ │
│ │ └───────────────────────────────────────────────────┘ │
│ └─────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

### 4. Configuration Editor (Modal/Overlay)

```
┌─────────────────────────────────────────────────────────────┐
│ Edit Configuration                                      [✕]  │
├─────────────────────────────────────────────────────────────┤
│ ┌─── Mode Selector ───────────────────────────────────────┐ │
│ │ [🎯 Guided] [⚙️ Advanced] [📝 JSON Editor]               │ │
│ └─────────────────────────────────────────────────────────┘ │
│                                                            │
│ ┌─── Guided Mode ─────────────────────────────────────────┐ │
│ │ MCP Server Configuration                                │ │
│ │ ┌─ Command Path ──────────────────────────────────────┐ │
│ │ │ [cu                    ] [📁 Browse] [🔍 Auto-find]  │ │
│ │ └───────────────────────────────────────────────────┘ │
│ │                                                        │ │
│ │ Arguments                                              │ │
│ │ ┌─ Args ──────────────────────────────────────────────┐ │
│ │ │ [stdio                 ] [+ Add Argument]           │ │
│ │ └───────────────────────────────────────────────────┘ │
│ │                                                        │ │
│ │ Security Settings                                      │ │
│ │ ┌─ Timeout (seconds) ─────────────────────────────────┐ │
│ │ │ [120    ] [Slider: 30-300]                         │ │
│ │ └───────────────────────────────────────────────────┘ │
│ │                                                        │ │
│ │ Command Allowlist                                      │ │
│ │ ┌─ Patterns ──────────────────────────────────────────┐ │
│ │ │ environment_*    [✓] [Edit] [Delete]               │ │
│ │ │ list_*           [✓] [Edit] [Delete]               │ │
│ │ │ inspect_*        [✓] [Edit] [Delete]               │ │
│ │ │ [+ Add Pattern]                                    │ │
│ │ └───────────────────────────────────────────────────┘ │
│ └─────────────────────────────────────────────────────────┘ │
│                                                            │
│ ┌─── Actions ─────────────────────────────────────────────┐ │
│ │ [🧪 Test Configuration] [💾 Save] [❌ Cancel]           │ │
│ └─────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

### 5. Audit Log View

```
┌─────────────────────────────────────────────────────────────┐
│ Configuration Audit Log                                      │
├─────────────────────────────────────────────────────────────┤
│ ┌─── Filters ─────────────────────────────────────────────┐ │
│ │ Date Range: [Last 30 days ▼] User: [All users ▼]       │ │
│ │ Action: [All actions ▼] Repository: [All repos ▼]       │ │
│ │ [🔍 Search logs...                              ] [Apply] │ │
│ └─────────────────────────────────────────────────────────┘ │
│                                                            │
│ ┌─── Log Entries ─────────────────────────────────────────┐ │
│ │ ┌─ 2024-07-07 14:30:25 ──────────────────────────────┐ │
│ │ │ 👤 alice@company.com                                │ │
│ │ │ 🔧 Updated global configuration                     │ │
│ │ │ ├─ Changed timeout: 60s → 120s                      │ │
│ │ │ ├─ Added allowlist pattern: merge_*                 │ │
│ │ │ └─ [View Details] [View Diff]                       │ │
│ │ └───────────────────────────────────────────────────┘ │
│ │                                                        │ │
│ │ ┌─ 2024-07-07 13:15:10 ──────────────────────────────┐ │
│ │ │ 👤 bob@company.com                                  │ │
│ │ │ 🏗️ Created repository configuration                 │ │
│ │ │ ├─ Repository: my-project                           │ │
│ │ │ ├─ Inherited from global                            │ │
│ │ │ └─ [View Details] [Rollback]                        │ │
│ │ └───────────────────────────────────────────────────┘ │
│ │                                                        │ │
│ │ ┌─ 2024-07-07 12:00:00 ──────────────────────────────┐ │
│ │ │ 👤 system                                           │ │
│ │ │ ⚠️ Configuration validation failed                   │ │
│ │ │ ├─ Invalid command path: /usr/bin/cu                │ │
│ │ │ ├─ Rollback triggered automatically                 │ │
│ │ │ └─ [View Error Details]                             │ │
│ │ └───────────────────────────────────────────────────┘ │
│ └─────────────────────────────────────────────────────────┘ │
│                                                            │
│ ┌─── Export ───────────────────────────────────────────────┐ │
│ │ [📥 Export CSV] [📋 Copy JSON] [📧 Email Report]         │ │
│ └─────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

## Mobile Responsive Design

### Mobile Dashboard (Collapsed)
```
┌─────────────────────────┐
│ ☰ Amp Configuration    │
├─────────────────────────┤
│ Status: ✓ Active        │
│ 🔧 3 Repos  ⚠️ 1 Warning │
│                         │
│ [🚀 Quick Setup]        │
│ [🔧 Advanced]           │
│ [📊 Analytics]          │
│ [👥 Teams]              │
│                         │
│ ┌─ Global Settings ───┐ │
│ │ Container Use       │ │
│ │ ✓ Active  [Edit]    │ │
│ └─────────────────────┘ │
│                         │
│ ┌─ Repositories ──────┐ │
│ │ 📁 container-use... │ │
│ │ 📁 my-project      │ │
│ │ 📁 test-repo       │ │
│ │ [View All]         │ │
│ └─────────────────────┘ │
└─────────────────────────┘
```

## Component Specifications

### Form Components
- **Input Fields**: Standard text inputs with validation
- **Dropdowns**: Multi-select and single-select with search
- **Toggles**: For boolean settings with clear labels
- **Sliders**: For numeric ranges with live preview
- **Code Editors**: JSON/YAML syntax highlighting

### Navigation Components
- **Breadcrumbs**: Clear navigation path
- **Tabs**: For organizing related settings
- **Sidebar**: Collapsible navigation menu
- **Quick Actions**: Floating action button for mobile

### Feedback Components
- **Status Indicators**: Real-time connection status
- **Validation Messages**: Inline error/success feedback
- **Progress Indicators**: For async operations
- **Notifications**: Toast messages for actions

### Data Display Components
- **Tables**: Sortable, filterable configuration lists
- **Cards**: Repository and role configuration cards
- **Charts**: Usage analytics and audit timeline
- **Diff Viewer**: Configuration change comparison

## Accessibility Features

### Keyboard Navigation
- Tab order follows logical flow
- All interactive elements keyboard accessible
- Keyboard shortcuts for common actions
- Focus indicators clearly visible

### Screen Reader Support
- Semantic HTML structure
- ARIA labels and descriptions
- Form validation announcements
- Status update announcements

### Visual Accessibility
- High contrast mode support
- Scalable text (up to 200%)
- Color not sole indicator of meaning
- Clear visual hierarchy

## Performance Considerations

### Loading Strategies
- Progressive loading for large configurations
- Skeleton screens during data fetch
- Optimistic updates for responsive UI
- Background sync for offline changes

### Error Handling
- Graceful degradation for network issues
- Clear error messages with recovery options
- Retry mechanisms for failed operations
- Rollback capabilities for invalid configurations

## Implementation Notes

### Framework Requirements
- React 18+ with Hooks
- TypeScript for type safety
- Styled Components or CSS Modules
- React Query for data management
- React Router for navigation

### Testing Strategy
- Unit tests for all components
- Integration tests for user flows
- Visual regression testing
- Accessibility testing
- Cross-browser compatibility testing

### Development Phases
1. **Phase 1**: Core configuration editing
2. **Phase 2**: Permission and role management
3. **Phase 3**: Audit logging and analytics
4. **Phase 4**: Team sharing and collaboration
5. **Phase 5**: Mobile optimization and PWA features