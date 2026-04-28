class State {
    constructor() {
        this.data = {
            dishes: [],
            customers: [],
            orders: [],
            currentView: 'dashboard',
            params: {}
        };
        this.listeners = [];
    }

    subscribe(listener) {
        this.listeners.push(listener);
    }

    setState(newData) {
        this.data = { ...this.data, ...newData };
        this.notify();
    }

    notify() {
        this.listeners.forEach(listener => listener(this.data));
    }
}

export const state = new State();

import { Dishes } from './components/dishes.js';
import { Customers } from './components/customers.js';
import { OrderForm } from './components/order_form.js';
import { Reports } from './components/reports.js';
import { CustomerHistory } from './components/customer_history.js';
import './components/dish_form.js';
import './components/customer_form.js';

window.addEventListener('DOMContentLoaded', () => {
    renderNav();
    state.notify(); // Initial render
});

function renderNav() {
    const nav = document.getElementById('main-nav');
    nav.innerHTML = `
        <button onclick="window.setView('dashboard')">Dashboard</button>
        <button onclick="window.setView('dishes')">Dishes</button>
        <button onclick="window.setView('customers')">Customers</button>
        <button onclick="window.setView('orders')">Orders</button>
        <button onclick="window.setView('reports')">Reports</button>
    `;
}

window.setView = (view, params = {}) => {
    state.setState({ currentView: view, params: params });
};

window.viewCustomerHistory = (id) => {
    window.setView('customer_history', { customerId: id });
};

state.subscribe(async (data) => {
    const app = document.getElementById('app');
    switch (data.currentView) {
        case 'dishes':
            app.innerHTML = await Dishes.render();
            break;
        case 'customers':
            app.innerHTML = await Customers.render();
            break;
        case 'orders':
            app.innerHTML = await OrderForm.render();
            break;
        case 'reports':
            app.innerHTML = await Reports.render();
            break;
        case 'customer_history':
            app.innerHTML = await CustomerHistory.render(data.params.customerId);
            break;
        case 'dashboard':
            app.innerHTML = `
                <div class="dashboard">
                    <h1>Restaurant Dashboard</h1>
                    <div class="nav-hub">
                        <button onclick="window.setView('dishes')">Manage Dishes</button>
                        <button onclick="window.setView('customers')">Manage Customers</button>
                        <button onclick="window.setView('orders')">New Order</button>
                        <button onclick="window.setView('reports')">View Reports</button>
                    </div>
                </div>
            `;
            break;
        default:
            app.innerHTML = `<h1>View: ${data.currentView}</h1>`;
    }
});
