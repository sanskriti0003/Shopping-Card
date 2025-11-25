import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { itemAPI, cartAPI, orderAPI } from '../services/api';
import './ListItems.css';

function ListItems() {
  const [items, setItems] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [cart, setCart] = useState(null);
  const [successMessage, setSuccessMessage] = useState('');
  const navigate = useNavigate();

  useEffect(() => {
    const token = localStorage.getItem('token');
    if (!token) {
      navigate('/login');
      return;
    }
    fetchItems();
    fetchCart();
  }, [navigate]);

  const fetchItems = async () => {
    try {
      const response = await itemAPI.getItems();
      setItems(response.data);
      setLoading(false);
    } catch (error) {
      setError('Failed to load items');
      setLoading(false);
    }
  };

  const fetchCart = async () => {
    try {
      const response = await cartAPI.getCart();
      setCart(response.data);
    } catch (error) {
      // Cart might not exist yet, that's okay
      setCart(null);
    }
  };

  const handleAddToCart = async (itemId) => {
    try {
      let itemIds = [itemId];
      if (cart && cart.cart_items) {
        const existingItemIds = cart.cart_items.map(ci => ci.item_id);
        itemIds = [...new Set([...existingItemIds, itemId])];
      }
      await cartAPI.addToCart(itemIds);
      await fetchCart();
      setSuccessMessage('Item added to cart!');
      setTimeout(() => setSuccessMessage(''), 3000);
    } catch (error) {
      window.alert('Failed to add item to cart');
    }
  };

  const handleShowCart = () => {
    if (!cart || !cart.cart_items || cart.cart_items.length === 0) {
      window.alert('Cart is empty');
      return;
    }

    const cartInfo = cart.cart_items.map(ci => 
      `Cart ID: ${ci.cart_id}, Item ID: ${ci.item_id}`
    ).join('\n');
    
    window.alert(`Cart Items:\n\n${cartInfo}`);
  };

  const handleShowOrderHistory = async () => {
    try {
      const response = await orderAPI.getUserOrders();
      const orders = response.data;
      if (orders.length === 0) {
        window.alert('No orders found');
        return;
      }
      const orderIds = orders.map(o => o.id).join(', ');
      window.alert(`Order History:\n\nOrder IDs: ${orderIds}`);
    } catch (error) {
      window.alert('Failed to fetch order history');
    }
  };

  const handleCheckout = async () => {
    if (!cart || !cart.cart_items || cart.cart_items.length === 0) {
      window.alert('Cart is empty');
      return;
    }

    try {
      await orderAPI.createOrder(cart.id);
      setSuccessMessage('Order successful!');
      setTimeout(() => {
        setSuccessMessage('');
        fetchCart();
        fetchItems();
      }, 2000);
    } catch (error) {
      if (error.response && error.response.data && error.response.data.error) {
        window.alert(error.response.data.error);
      } else {
        window.alert('Failed to create order');
      }
    }
  };

  if (loading) {
    return <div className="loading">Loading items...</div>;
  }

  if (error) {
    return <div className="error">{error}</div>;
  }

  return (
    <div className="container">
      {successMessage && (
        <div className="success-message">{successMessage}</div>
      )}
      
      <div className="items-header">
        <h1>Available Items</h1>
        <div className="header-buttons">
          <button className="header-btn" onClick={handleCheckout}>
            Checkout
          </button>
          <button className="header-btn secondary" onClick={handleShowCart}>
            Cart
          </button>
          <button className="header-btn info" onClick={handleShowOrderHistory}>
            Order History
          </button>
        </div>
      </div>

      <div className="items-grid">
        {items.length === 0 ? (
          <div className="error">No items available</div>
        ) : (
          items.map((item) => (
            <div key={item.id} className="item-card">
              <h3>{item.name}</h3>
              <p>Item ID: {item.id}</p>
              <button
                className="add-to-cart-btn"
                onClick={() => handleAddToCart(item.id)}
              >
                Add to Cart
              </button>
            </div>
          ))
        )}
      </div>
    </div>
  );
}

export default ListItems;



