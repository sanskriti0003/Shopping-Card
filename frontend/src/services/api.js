import axios from 'axios';

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add auth token to requests
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token');
    if (token) {
      config.headers.Authorization = token;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

export const userAPI = {
  signup: (username, password) =>
    api.post('/users', { username, password }),

  login: (username, password) =>
    api.post('/users/login', { username, password }),
};

export const itemAPI = {
  getItems: () => api.get('/items'),
  createItem: (name) => api.post('/items', { name }),
};

export const cartAPI = {
  getCart: () => api.get('/carts/me'),
  addToCart: (itemIds) => api.post('/carts', { item_ids: itemIds }),
};

export const orderAPI = {
  createOrder: (cartId) => api.post('/orders', { cart_id: cartId }),
  getUserOrders: () => api.get('/orders/me'),
};

export default api;



