import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { userAPI } from '../services/api';

function Login() {
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [isSignup, setIsSignup] = useState(false);
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();

  const handleSubmit = async (e) => {
    e.preventDefault();
    setLoading(true);

    try {
      if (isSignup) {
        // Signup
        await userAPI.signup(username, password);
        // After signup, login automatically
        const response = await userAPI.login(username, password);
        localStorage.setItem('token', response.data.token);
        navigate('/items');
      } else {
        // Login
        const response = await userAPI.login(username, password);
        localStorage.setItem('token', response.data.token);
        navigate('/items');
      }
    } catch (error) {
      setLoading(false);
      if (error.response && error.response.data && error.response.data.error) {
        window.alert(error.response.data.error);
      } else {
        window.alert('Invalid username/password');
      }
    }
  };

  return (
    <div className="login-container">
      <div className="login-box">
        <h2>{isSignup ? 'Sign Up' : 'Login'}</h2>
        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label htmlFor="username">Username</label>
            <input
              type="text"
              id="username"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              required
              disabled={loading}
            />
          </div>
          <div className="form-group">
            <label htmlFor="password">Password</label>
            <input
              type="password"
              id="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              disabled={loading}
            />
          </div>
          <button type="submit" className="btn" disabled={loading}>
            {loading ? 'Loading...' : (isSignup ? 'Sign Up' : 'Login')}
          </button>
          <button
            type="button"
            className="btn btn-secondary"
            onClick={() => setIsSignup(!isSignup)}
            disabled={loading}
          >
            {isSignup ? 'Already have an account? Login' : 'Need an account? Sign Up'}
          </button>
        </form>
      </div>
    </div>
  );
}

export default Login;



