import { api } from '../api.js';

export const Customers = {
    async render() {
        const customers = await api.get('/customers');
        return `
            <section>
                <h2>Customer Registry</h2>
                <input type="text" id="customer-search" placeholder="Search customers..." oninput="window.searchCustomers(this.value)">
                <button onclick="window.showCustomerForm()">Add Customer</button>
                <table id="customers-table">
                    <thead>
                        <tr>
                            <th>Name</th>
                            <th>Phone</th>
                            <th>Email</th>
                            <th>Total Orders</th>
                            <th>Actions</th>
                        </tr>
                    </thead>
                    <tbody>
                        ${this.renderRows(customers)}
                    </tbody>
                </table>
            </section>
        `;
    },

    renderRows(customers) {
        return customers.map(c => `
            <tr>
                <td>${c.nome}</td>
                <td>${c.telefone}</td>
                <td>${c.email}</td>
                <td>${c.total_pedidos}</td>
                <td>
                    <button onclick="window.viewCustomerHistory(${c.id})">History</button>
                    <button onclick="window.editCustomer(${c.id})">Edit</button>
                    <button onclick="window.deleteCustomer(${c.id})">Delete</button>
                </td>
            </tr>
        `).join('');
    }
};

let searchTimeout;
window.searchCustomers = async (query) => {
    clearTimeout(searchTimeout);
    searchTimeout = setTimeout(async () => {
        const customers = await api.get(`/customers?q=${encodeURIComponent(query)}`);
        document.querySelector('#customers-table tbody').innerHTML = Customers.renderRows(customers);
    }, 300);
};

window.deleteCustomer = async (id) => {
    if (confirm('Are you sure you want to delete this customer?')) {
        try {
            await api.delete(`/customers/${id}`);
            window.setView('customers');
        } catch (e) {
            alert(e.message);
        }
    }
};
