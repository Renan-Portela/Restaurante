import { api } from '../api.js';

export const OrderForm = {
    async render() {
        const customers = await api.get('/customers');
        const dishes = await api.get('/dishes');
        const availableDishes = dishes.filter(d => d.disponibilidade);

        return `
            <section>
                <h2>New Order</h2>
                <form id="order-form" onsubmit="window.saveOrder(event)">
                    <label>Customer: 
                        <select name="customer_id" required>
                            <option value="">Select Customer</option>
                            ${customers.map(c => `<option value="${c.id}">${c.nome}</option>`).join('')}
                        </select>
                    </label>
                    <div id="order-items">
                        <h3>Items</h3>
                        <div class="item-row">
                            <select name="dish_id[]" required onchange="window.updateOrderSummary()">
                                <option value="">Select Dish</option>
                                ${availableDishes.map(d => `<option value="${d.id}" data-price="${d.preco}">${d.nome} ($${d.preco})</option>`).join('')}
                            </select>
                            <input type="number" name="quantity[]" value="1" min="1" required oninput="window.updateOrderSummary()">
                        </div>
                    </div>
                    <button type="button" onclick="window.addOrderItem()">Add Another Dish</button>
                    
                    <div id="order-summary">
                        <hr>
                        <p>Total: $<span id="order-total">0.00</span></p>
                    </div>

                    <button type="submit">Finalize Order</button>
                    <button type="button" onclick="window.setView('dashboard')">Cancel</button>
                </form>
            </section>
        `;
    }
};

window.addOrderItem = async () => {
    const dishes = await api.get('/dishes');
    const availableDishes = dishes.filter(d => d.disponibilidade);
    const row = document.createElement('div');
    row.className = 'item-row';
    row.innerHTML = `
        <select name="dish_id[]" required onchange="window.updateOrderSummary()">
            <option value="">Select Dish</option>
            ${availableDishes.map(d => `<option value="${d.id}" data-price="${d.preco}">${d.nome} ($${d.preco})</option>`).join('')}
        </select>
        <input type="number" name="quantity[]" value="1" min="1" required oninput="window.updateOrderSummary()">
        <button type="button" onclick="this.parentElement.remove(); window.updateOrderSummary();">Remove</button>
    `;
    document.getElementById('order-items').appendChild(row);
};

window.updateOrderSummary = () => {
    let total = 0;
    const items = document.querySelectorAll('.item-row');
    items.forEach(row => {
        const select = row.querySelector('select');
        const quantity = row.querySelector('input').value;
        const selectedOption = select.options[select.selectedIndex];
        if (selectedOption && selectedOption.dataset.price) {
            total += parseFloat(selectedOption.dataset.price) * parseInt(quantity);
        }
    });
    document.getElementById('order-total').innerText = total.toFixed(2);
};

window.saveOrder = async (event) => {
    event.preventDefault();
    const formData = new FormData(event.target);
    const customerId = parseInt(formData.get('customer_id'));
    const dishIds = formData.getAll('dish_id[]');
    const quantities = formData.getAll('quantity[]');

    const items = dishIds.map((id, index) => ({
        dish_id: parseInt(id),
        quantidade: parseInt(quantities[index])
    })).filter(item => item.dish_id);

    if (items.length === 0) {
        alert('Please add at least one dish');
        return;
    }

    if (!confirm('Finalize this order?')) return;

    try {
        await api.post('/orders', { customer_id: customerId, items });
        alert('Order finalized successfully!');
        window.setView('dashboard');
    } catch (e) {
        alert(e.message);
    }
};
