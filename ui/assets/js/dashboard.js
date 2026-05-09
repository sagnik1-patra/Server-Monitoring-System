// Charts Initialization
const cpuCtx = document.getElementById('cpuChart').getContext('2d');
const ramCtx = document.getElementById('ramChart').getContext('2d');

const chartConfig = (label, color) => ({
    type: 'line',
    data: {
        labels: Array(20).fill(''),
        datasets: [{
            label: label,
            data: Array(20).fill(0),
            borderColor: color,
            backgroundColor: color + '22',
            fill: true,
            tension: 0.4,
            pointRadius: 0
        }]
    },
    options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: { legend: { display: false } },
        scales: {
            y: { min: 0, max: 100, grid: { color: 'rgba(255,255,255,0.05)' }, ticks: { color: '#94a3b8' } },
            x: { display: false }
        }
    }
});

const cpuChart = new Chart(cpuCtx, chartConfig('CPU', '#4f46e5'));
const ramChart = new Chart(ramCtx, chartConfig('RAM', '#10b981'));

// WebSocket Connection
const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
const socket = new WebSocket(`${protocol}//${window.location.host}/ws`);

socket.onmessage = (event) => {
    const data = JSON.parse(event.data);
    
    if (data.cpu_usage !== undefined) {
        updateMetrics(data);
    } else if (Array.isArray(data)) {
        updateContainers(data);
    } else if (data.level) {
        appendLog(data);
    }
};

function updateMetrics(data) {
    // Update Charts
    updateChart(cpuChart, data.cpu_usage);
    updateChart(ramChart, data.ram_usage);

    // Update Text
    document.getElementById('cpu-percent').innerText = `${data.cpu_usage.toFixed(1)}%`;
    document.getElementById('ram-percent').innerText = `${data.ram_usage.toFixed(1)}%`;
    document.getElementById('disk-percent').innerText = `${data.disk_usage.toFixed(1)}%`;
    document.getElementById('disk-progress').style.width = `${data.disk_usage}%`;
    document.getElementById('uptime-val').innerText = formatUptime(data.uptime);
}

function updateChart(chart, value) {
    chart.data.datasets[0].data.shift();
    chart.data.datasets[0].data.push(value);
    chart.update('none');
}

function updateContainers(containers) {
    const list = document.getElementById('container-list');
    list.innerHTML = containers.map(c => `
        <div class="container-item">
            <div class="c-info">
                <h4>${c.name.replace('/', '')}</h4>
                <p>ID: ${c.id} | CPU: ${c.cpu}% | RAM: ${c.ram}%</p>
            </div>
            <span class="status-badge status-${c.state}">${c.state}</span>
        </div>
    `).join('');
}

function appendLog(log) {
    const terminal = document.getElementById('log-terminal');
    const line = document.createElement('div');
    line.className = `log-line log-${log.level.toLowerCase()}`;
    line.innerHTML = `[${log.timestamp}] <strong>${log.level}</strong>: ${log.message}`;
    terminal.prepend(line);
    
    // Keep only last 50 logs
    if (terminal.children.length > 50) terminal.lastChild.remove();
}

function formatUptime(seconds) {
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = seconds % 60;
    return `${h}h ${m}m ${s}s`;
}

// Initial Data Fetch
async function fetchInitialData() {
    try {
        const [containers, alerts, logs] = await Promise.all([
            fetch('/api/containers').then(r => r.json()),
            fetch('/api/alerts/history').then(r => r.json()),
            fetch('/api/logs').then(r => r.json())
        ]);
        
        updateContainers(containers);
        
        const alertList = document.getElementById('alert-list');
        if (alerts.length > 0) {
            alertList.innerHTML = alerts.map(a => `
                <div class="alert-item">
                    <strong>[${new Date(a.created_at).toLocaleTimeString()}]</strong> ${a.message}
                </div>
            `).join('');
        }

        const terminal = document.getElementById('log-terminal');
        logs.forEach(l => appendLog(l));
    } catch (e) {
        console.error("Failed to fetch initial data", e);
    }
}

document.getElementById('test-alert-btn').onclick = async () => {
    await fetch('/api/alerts/test', { method: 'POST' });
    alert("Test alert sent!");
};

fetchInitialData();
