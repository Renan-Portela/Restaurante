import { api } from '../api.js';

export const DishForm = {
    render(dish = {}) {
        return `
            <section>
                <h2>${dish.id ? 'Edit Dish' : 'Add New Dish'}</h2>
                <form id="dish-form" onsubmit="window.saveDish(event, ${dish.id || 'null'})">
                    <label>Name: <input type="text" name="nome" value="${dish.nome || ''}" required></label>
                    <label>Price: <input type="number" step="0.01" name="preco" value="${dish.preco || ''}" required></label>
                    <label>Ingredients: <textarea name="ingredientes">${dish.ingredientes || ''}</textarea></label>
                    <label>Category: 
                        <select name="categoria">
                            <option value="Entrada" ${dish.categoria === 'Entrada' ? 'selected' : ''}>Entrada</option>
                            <option value="Principal" ${dish.categoria === 'Principal' ? 'selected' : ''}>Principal</option>
                            <option value="Bebida" ${dish.categoria === 'Bebida' ? 'selected' : ''}>Bebida</option>
                            <option value="Sobremesa" ${dish.categoria === 'Sobremesa' ? 'selected' : ''}>Sobremesa</option>
                        </select>
                    </label>
                    <label>Available: <input type="checkbox" name="disponibilidade" ${dish.disponibilidade !== false ? 'checked' : ''}></label>
                    <button type="submit">Save</button>
                    <button type="button" onclick="window.setView('dishes')">Cancel</button>
                </form>
            </section>
        `;
    }
};

window.showDishForm = async () => {
    const app = document.getElementById('app');
    app.innerHTML = DishForm.render();
};

window.editDish = async (id) => {
    const dishes = await api.get('/dishes'); // In real app, get by ID
    const dish = dishes.find(d => d.id === id);
    const app = document.getElementById('app');
    app.innerHTML = DishForm.render(dish);
};

window.saveDish = async (event, id) => {
    event.preventDefault();
    const formData = new FormData(event.target);
    const data = {
        nome: formData.get('nome'),
        preco: parseFloat(formData.get('preco')),
        ingredientes: formData.get('ingredientes'),
        categoria: formData.get('categoria'),
        disponibilidade: formData.get('disponibilidade') === 'on'
    };

    if (id) {
        if (!confirm('Are you sure you want to update this dish?')) return;
        await api.put(`/dishes/${id}`, data);
    } else {
        await api.post('/dishes', data);
    }
    window.setView('dishes');
};
