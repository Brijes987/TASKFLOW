import axios from 'axios';
import type { AuthResponse, Project, Task } from '../types';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

const api = axios.create({
  baseURL: API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add auth token to requests
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Auth API
export const authAPI = {
  register: (name: string, email: string, password: string) =>
    api.post<AuthResponse>('/auth/register', { name, email, password }),
  
  login: (email: string, password: string) =>
    api.post<AuthResponse>('/auth/login', { email, password }),
};

// Projects API
export const projectsAPI = {
  list: () => api.get<{ projects: Project[] }>('/projects'),
  
  create: (name: string, description?: string) =>
    api.post<Project>('/projects', { name, description }),
  
  get: (id: string) => api.get<Project>(`/projects/${id}`),
  
  update: (id: string, data: { name?: string; description?: string }) =>
    api.patch<Project>(`/projects/${id}`, data),
  
  delete: (id: string) => api.delete(`/projects/${id}`),
};

// Tasks API
export const tasksAPI = {
  list: (projectId: string, filters?: { status?: string; assignee?: string }) => {
    const params = new URLSearchParams();
    if (filters?.status) params.append('status', filters.status);
    if (filters?.assignee) params.append('assignee', filters.assignee);
    return api.get<{ tasks: Task[] }>(`/projects/${projectId}/tasks?${params}`);
  },
  
  create: (projectId: string, data: {
    title: string;
    description?: string;
    priority?: string;
    assignee_id?: string;
    due_date?: string;
  }) => api.post<Task>(`/projects/${projectId}/tasks`, data),
  
  update: (id: string, data: {
    title?: string;
    description?: string;
    status?: string;
    priority?: string;
    assignee_id?: string;
    due_date?: string;
  }) => api.patch<Task>(`/tasks/${id}`, data),
  
  delete: (id: string) => api.delete(`/tasks/${id}`),
};

export default api;
