import { api } from '../api.js';

export const Dishes = {
    async render() {
        const dishes = await api.get('/dishes');
        return `
            <section>
                <h2>Dishes Catalog</h2>
                <input type="text" id="dish-search" placeholder="Search dishes..." oninput="window.searchDishes(this.value)">
                <button onclick="window.showDishForm()">Add Dish</button>
                <table id="dishes-table">
                    <thead>
                        <tr>
                            <th>Name</th>
                            <th>Price</th>
                            <th>Category</th>
                            <th>Availability</th>
                            <th>Actions</th>
                        </tr>
                    </thead>
                    <tbody>
                        ${this.renderRows(dishes)}
                    </tbody>
                </table>
            </section>
        `;
    },

    renderRows(dishes) {
        return dishes.map(d => `
            <tr>
                <td>${d.nome}</td>
                <td>$${d.preco.toFixed(2)}</td>
                <td>${d.categoria}</td>
                <td>${d.disponibilidade ? '✅' : '❌'}</td>
                <td>
                    <button onclick="window.editDish(${d.id})">Edit</button>
                    <button onclick="window.deleteDish(${d.id})">Delete</button>
                </td>
            </tr>
        `).join('');
    }
};

let searchTimeout;
window.searchDishes = async (query) => {
    clearTimeout(searchTimeout);
    searchTimeout = setTimeout(async () => {
        const dishes = await api.get(`/dishes?q=${encodeURIComponent(query)}`);
        document.querySelector('#dishes-table tbody').innerHTML = Dishes.renderRows(dishes);
    }, 300);
};

window.deleteDish = async (id) => {
    if (confirm('Are you sure you want to delete this dish?')) {
        await api.delete(`/dishes/${id}`);
        window.setView('dishes');
    }
};
