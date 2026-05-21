const API_URL = '/api/v1';

// Get token from local storage
function getToken() {
    return localStorage.getItem('jwt_token');
}

// Set token in local storage
function setToken(token) {
    localStorage.setItem('jwt_token', token);
}

// Remove token from local storage
function removeToken() {
    localStorage.removeItem('jwt_token');
}

// Core API fetcher with authorization handling
async function fetchAPI(endpoint, method = 'GET', body = null) {
    const headers = {
        'Content-Type': 'application/json',
    };

    const token = getToken();
    if (token) {
        headers['Authorization'] = `Bearer ${token}`;
    }

    const config = {
        method: method,
        headers: headers,
    };

    if (body) {
        config.body = JSON.stringify(body);
    }

    try {
        const response = await fetch(`${API_URL}${endpoint}`, config);
        const data = await response.json();

        if (response.status === 401) {
            // Token expired or invalid
            removeToken();
            window.location.href = 'index.html';
            throw new Error('Unauthorized');
        }

        if (!response.ok) {
            throw new Error(data.message || data.error || 'API Request Failed');
        }

        return data;
    } catch (error) {
        console.error('API Error:', error);
        throw error;
    }
}

// API Service Object
const api = {
    auth: {
        register: (name, email, password) => fetchAPI('/auth/register', 'POST', { name, email, password }),
        login: (email, password) => fetchAPI('/auth/login', 'POST', { email, password }),
        me: () => fetchAPI('/auth/me', 'GET')
    },
    todos: {
        getAll: () => fetchAPI('/todos', 'GET'),
        create: (title, description) => fetchAPI('/todos', 'POST', { title, description }),
        update: (id, title, description, is_completed) => fetchAPI(`/todos/${id}`, 'PUT', { title, description, is_completed }),
        delete: (id) => fetchAPI(`/todos/${id}`, 'DELETE')
    },
    users: {
        getAll: () => fetchAPI('/users', 'GET')
    }
};
