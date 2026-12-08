(function () {
    const tbody = document.querySelector('.kern-table__body');

    // --- Filter by Bildungsgang (cells[2]) ---

    function applyFilter() {
        const bg = document.querySelector('input[name="filter-bg"]:checked').value;
        tbody.querySelectorAll('.kern-table__row').forEach(row => {
            row.hidden = bg ? row.cells[2].textContent.trim() !== bg : false;
        });
    }

    document.querySelectorAll('input[name="filter-bg"]').forEach(input => {
        input.addEventListener('change', () => {
            input.closest('details').removeAttribute('open');
            applyFilter();
        });
    });

    // --- Sort by Datum (cells[3]) ---
    // Parses "heute, HH:MM", "gestern, HH:MM", and "DD.MM.YYYY" into Date objects.

    function parseDate(text) {
        const now = new Date();
        if (text.startsWith('heute')) {
            const [h, m] = text.split(', ')[1].split(':').map(Number);
            return new Date(now.getFullYear(), now.getMonth(), now.getDate(), h, m);
        }
        if (text.startsWith('gestern')) {
            const [h, m] = text.split(', ')[1].split(':').map(Number);
            return new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1, h, m);
        }
        const [d, mo, y] = text.split('.').map(Number);
        return new Date(y, mo - 1, d);
    }

    function applySort() {
        const dir = document.querySelector('input[name="sort-datum"]:checked').value;
        const rows = Array.from(tbody.querySelectorAll('.kern-table__row'));
        rows.sort((a, b) => {
            const da = parseDate(a.cells[3].textContent.trim());
            const db = parseDate(b.cells[3].textContent.trim());
            return dir === 'asc' ? da - db : db - da;
        });
        rows.forEach(row => tbody.appendChild(row));
    }

    document.querySelectorAll('input[name="sort-datum"]').forEach(input => {
        input.addEventListener('change', () => {
            input.closest('details').removeAttribute('open');
            applySort();
        });
    });

    // --- Close open dropdowns on outside click ---

    document.addEventListener('click', e => {
        if (!e.target.closest('.col-filter')) {
            document.querySelectorAll('.col-filter[open]').forEach(d => d.removeAttribute('open'));
        }
    });
})();
