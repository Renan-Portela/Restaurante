import { api } from '../api.js';

export const Reports = {
    async render() {
        const rankings = await api.get('/reports/rankings');
        const outOfStock = await api.get('/reports/out-of-stock');
        
        return `
            <section>
                <h2>Business Reports</h2>
                <div class="report-grid">
                    <div class="report-card">
                        <h3>Top Selling Dishes</h3>
                        <ul>
                            ${rankings.top_dishes?.map(d => `<li>${d.name}: ${d.total} sold</li>`).join('') || 'No sales data'}
                        </ul>
                    </div>
                    <div class="report-card">
                        <h3>Most Active Customers</h3>
                        <ul>
                            ${rankings.top_customers?.map(c => `<li>${c.name}: ${c.total_pedidos} orders</li>`).join('') || 'No activity data'}
                        </ul>
                    </div>
                    <div class="report-card">
                        <h3>Out of Stock</h3>
                        <ul>
                            ${outOfStock.map(d => `<li>${d.nome} (${d.categoria})</li>`).join('') || 'All items in stock'}
                        </ul>
                    </div>
                    <div class="report-card">
                        <h3>Revenue Search</h3>
                        <label>Start: <input type="date" id="rev-start"></label>
                        <label>End: <input type="date" id="rev-end"></label>
                        <button onclick="window.calculateRevenue()">Calculate</button>
                        <p>Total Revenue: $<span id="rev-total">0.00</span></p>
                    </div>
                </div>
            </section>
        `;
    }
};

window.calculateRevenue = async () => {
    const start = document.getElementById('rev-start').value;
    const end = document.getElementById('rev-end').value;
    const res = await api.get(`/reports/revenue?start=${start}&end=${end}`);
    document.getElementById('rev-total').innerText = res.total_revenue.toFixed(2);
};
