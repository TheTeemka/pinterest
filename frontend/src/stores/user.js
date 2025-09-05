import { defineStore } from 'pinia';
import axios from 'axios';

export const useUserStore = defineStore('user', {
  state: () => ({
    userData: null,
  }),
  actions: {
    async fetchUser() {
      if (!this.userData) {
        try {
          const res = await axios.get('/api/auth/me');
          this.userData = res.data;
        } catch {
          this.userData = null;
        }
      }
    },
    logout() {
      this.userData = null;
      sessionStorage.removeItem('access_token');
    },
  },
});
