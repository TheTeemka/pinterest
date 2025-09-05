import axios from 'axios';

axios.interceptors.request.use(
  (config) => {
    const token = sessionStorage.getItem('access_token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

axios.interceptors.response.use(
  (response) => response,
  async (error) => {
    const originalRequest = error.config;
    if (
      error.response &&
      error.response.status === 401 &&
      !originalRequest._retry
    ) {
      originalRequest._retry = true;
      try {
        const response = await axios.post('/api/auth/refresh');
        const data = response.data;
        if (data.error) {
          throw new Error(data.error);
        }

        const access_token = data.access_token;

        sessionStorage.setItem('access_token', access_token);
        axios.defaults.headers.common['Authorization'] =
          `Bearer ${access_token}`;
        console.log(access_token);
        return axios(originalRequest);
      } catch (refreshError) {
        console.error('Token refresh failed:', refreshError);
        sessionStorage.removeItem('access_token');
        return Promise.reject(refreshError);
      }
    }
    return Promise.reject(error);
  }
);
