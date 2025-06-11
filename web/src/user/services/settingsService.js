import api from '../utils/apiClient';

const settingsService = {
  /**
   * Get user profile information
   */
  getProfile: async () => {
    try {
      const response = await api.get('/settings/profile');
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch profile');
    }
  },

  /**
   * Update user profile
   */
  updateProfile: async (profileData) => {
    try {
      const response = await api.put('/settings/profile', profileData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update profile');
    }
  },

  /**
   * Change password
   */
  changePassword: async (passwordData) => {
    try {
      const response = await api.put('/settings/password', passwordData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to change password');
    }
  },

  /**
   * Get email notification settings
   */
  getEmailSettings: async () => {
    try {
      const response = await api.get('/settings/notifications/email');
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch email settings');
    }
  },

  /**
   * Update email notification settings
   */
  updateEmailSettings: async (emailSettings) => {
    try {
      const response = await api.put('/settings/notifications/email', emailSettings);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update email settings');
    }
  },

  /**
   * Get system settings (admin only)
   */
  getSystemSettings: async () => {
    try {
      const response = await api.get('/settings/system');
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch system settings');
    }
  },

  /**
   * Update system settings (admin only)
   */
  updateSystemSettings: async (systemSettings) => {
    try {
      const response = await api.put('/settings/system', systemSettings);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update system settings');
    }
  },

  /**
   * Get app configuration
   */
  getAppConfig: async () => {
    try {
      const response = await api.get('/settings/config');
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch app configuration');
    }
  },

  /**
   * Update app configuration
   */
  updateAppConfig: async (config) => {
    try {
      const response = await api.put('/settings/config', config);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update app configuration');
    }
  },

  /**
   * Get backup settings
   */
  getBackupSettings: async () => {
    try {
      const response = await api.get('/settings/backup');
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch backup settings');
    }
  },

  /**
   * Create system backup
   */
  createBackup: async () => {
    try {
      const response = await api.post('/settings/backup/create');
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to create backup');
    }
  },

  /**
   * Get security settings
   */
  getSecuritySettings: async () => {
    try {
      const response = await api.get('/settings/security');
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch security settings');
    }
  },

  /**
   * Update security settings
   */
  updateSecuritySettings: async (securitySettings) => {
    try {
      const response = await api.put('/settings/security', securitySettings);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update security settings');
    }
  },

  /**
   * Enable two-factor authentication
   */
  enableTwoFactor: async () => {
    try {
      const response = await api.post('/settings/security/2fa/enable');
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to enable two-factor authentication');
    }
  },

  /**
   * Disable two-factor authentication
   */
  disableTwoFactor: async (password) => {
    try {
      const response = await api.post('/settings/security/2fa/disable', { password });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to disable two-factor authentication');
    }
  },

  /**
   * Get audit log settings
   */
  getAuditSettings: async () => {
    try {
      const response = await api.get('/settings/audit');
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch audit settings');
    }
  },

  /**
   * Get maintenance mode status
   */
  getMaintenanceStatus: async () => {
    try {
      const response = await api.get('/settings/maintenance');
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch maintenance status');
    }
  },

  /**
   * Toggle maintenance mode
   */
  toggleMaintenanceMode: async (enabled, message = '') => {
    try {
      const response = await api.put('/settings/maintenance', { enabled, message });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to toggle maintenance mode');
    }
  },

  /**
   * Export system settings
   */
  exportSettings: async () => {
    try {
      const response = await api.get('/settings/export', {
        responseType: 'blob'
      });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to export settings');
    }
  },

  /**
   * Import system settings
   */
  importSettings: async (file) => {
    try {
      const formData = new FormData();
      formData.append('settings', file);
      
      const response = await api.post('/settings/import', formData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        }
      });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to import settings');
    }
  }
};

export default settingsService;
