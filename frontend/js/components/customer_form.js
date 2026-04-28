import { api } from '../api.js';

export const CustomerForm = {
    render(customer = {}) {
        return `
            <section>
                <h2>${customer.id ? 'Edit Customer' : 'Add New Customer'}</h2>
                <form id="customer-form" onsubmit="window.saveCustomer(event, ${customer.id || 'null'})">
                    <label>Name: <input type="text" name="nome" value="${customer.nome || ''}" required></label>
                    <label>Phone: <input type="text" name="telefone" value="${customer.telefone || ''}"></label>
                    <label>Email: <input type="email" name="email" value="${customer.email || ''}"></label>
                    <button type="submit">Save</button>
                    <button type="button" onclick="window.setView('customers')">Cancel</button>
                </form>
            </section>
        `;
    }
};

window.showCustomerForm = () => {
    const app = document.getElementById('app');
    app.innerHTML = CustomerForm.render();
};

window.editCustomer = async (id) => {
    const customers = await api.get('/customers');
    const customer = customers.find(c => c.id === id);
    const app = document.getElementById('app');
    app.innerHTML = CustomerForm.render(customer);
};

window.saveCustomer = async (event, id) => {
    event.preventDefault();
    const formData = new FormData(event.target);
    const data = {
        nome: formData.get('nome'),
        telefone: formData.get('telefone'),
        email: formData.get('email')
    };

    if (id) {
        if (!confirm('Are you sure you want to update this customer?')) return;
        await api.put(`/customers/${id}`, data);
    } else {
        await api.post('/customers', data);
    }
    window.setView('customers');
};
