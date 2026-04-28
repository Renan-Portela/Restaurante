import { api } from '../api.js';

export const CustomerHistory = {
    async render(customerId) {
        const history = await api.get(`/orders/history/${customerId}`);
        const customer = await api.get(`/customers/${customerId}`);

        return `
            <section>
                <h2>Order History: ${customer ? customer.nome : 'Unknown'}</h2>
                <button onclick="window.setView('customers')">Back to Customers</button>
                <table>
                    <thead>
                        <tr>
                            <th>Order ID</th>
                            <th>Date</th>
                            <th>Total Value</th>
                            <th>Status</th>
                        </tr>
                    </thead>
                    <tbody>
                        ${history.length ? history.map(p => `
                            <tr>
                                <td>#${p.id}</td>
                                <td>${new Date(p.data_hora).toLocaleString()}</td>
                                <td>$${p.valor_total.toFixed(2)}</td>
                                <td>${p.status}</td>
                            </tr>
                        `).join('') : '<tr><td colspan="4">No orders found</td></tr>'}
                    </tbody>
                </table>
            </section>
        `;
    }
};
